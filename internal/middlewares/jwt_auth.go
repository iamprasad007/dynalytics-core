package middlewares

import (
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type JWKS struct {
	Keys []JWK `json:"keys"`
}

type JWK struct {
	Kid string `json:"kid"`
	Kty string `json:"kty"`
	N   string `json:"n"`
	E   string `json:"e"`
	Alg string `json:"alg"`
	Use string `json:"use"`
}

type JWKSCache struct {
	mu        sync.RWMutex
	keys      map[string]*rsa.PublicKey
	expiresAt time.Time
	url       string
}

func NewJWKSCache(jwksURL string) *JWKSCache {
	return &JWKSCache{
		keys: make(map[string]*rsa.PublicKey),
		url:  jwksURL,
	}
}

func (c *JWKSCache) refresh() error {
	resp, err := http.Get(c.url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var jwks JWKS
	if err := json.NewDecoder(resp.Body).Decode(&jwks); err != nil {
		return err
	}

	keys := make(map[string]*rsa.PublicKey)

	for _, k := range jwks.Keys {
		if k.Kty != "RSA" {
			continue
		}

		pub, err := buildRSAPublicKey(k.N, k.E)
		if err != nil {
			continue
		}

		keys[k.Kid] = pub
	}

	c.mu.Lock()
	c.keys = keys
	c.expiresAt = time.Now().Add(10 * time.Minute)
	c.mu.Unlock()

	return nil
}

func (c *JWKSCache) getKey(kid string) (*rsa.PublicKey, error) {
	c.mu.RLock()
	exp := c.expiresAt
	c.mu.RUnlock()

	if time.Now().After(exp) {
		if err := c.refresh(); err != nil {
			return nil, err
		}
	}

	c.mu.RLock()
	key := c.keys[kid]
	c.mu.RUnlock()

	if key == nil {
		_ = c.refresh()
		c.mu.RLock()
		key = c.keys[kid]
		c.mu.RUnlock()
	}

	if key == nil {
		return nil, errors.New("key not found")
	}

	return key, nil
}

func buildRSAPublicKey(nStr, eStr string) (*rsa.PublicKey, error) {
	nb, err := base64.RawURLEncoding.DecodeString(nStr)
	if err != nil {
		return nil, err
	}

	eb, err := base64.RawURLEncoding.DecodeString(eStr)
	if err != nil {
		return nil, err
	}

	n := new(big.Int).SetBytes(nb)

	e := 0
	for _, b := range eb {
		e = e<<8 + int(b)
	}

	return &rsa.PublicKey{N: n, E: e}, nil
}

// KeycloakJWTAuth validates JWT tokens from Keycloak
func KeycloakJWTAuth(jwks *JWKSCache, expectedIssuer string) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")

		if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "missing bearer token"})
			c.Abort()
			return
		}

		tokenStr := strings.TrimPrefix(auth, "Bearer ")

		token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
			kid, ok := token.Header["kid"].(string)
			if !ok {
				return nil, errors.New("missing kid")
			}

			return jwks.getKey(kid)
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "invalid token"})
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "invalid claims"})
			c.Abort()
			return
		}

		iss, _ := claims["iss"].(string)
		// Remove port from issuer URLs for comparison
		// Expected: http://keycloak-svc.dynalytics-core.svc.cluster.local/realms/dynalytics
		// Token may have: http://keycloak-svc.dynalytics-core.svc.cluster.local:8081/realms/dynalytics
		normalizeIssuer := func(url string) string {
			// Remove port (:XXXX) if present
			parts := strings.Split(url, "/realms/")
			if len(parts) == 2 {
				base := strings.Split(parts[0], ":")
				return base[0] + "/realms/" + parts[1]
			}
			return url
		}
		
		normalizedExpected := normalizeIssuer(expectedIssuer)
		normalizedToken := normalizeIssuer(iss)
		
		if normalizedToken != normalizedExpected {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "invalid issuer"})
			c.Abort()
			return
		}

		sub, _ := claims["sub"].(string)
		email, _ := claims["email"].(string)
		username, _ := claims["preferred_username"].(string)

		c.Set("kc_sub", sub)
		c.Set("kc_email", email)
		c.Set("kc_username", username)

		c.Next()
	}
}
