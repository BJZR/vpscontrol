package handlers

import (
	"bufio"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type tokenClaims struct {
	UserID string `json:"user_id"`
	Root   bool   `json:"root"`
	Exp    int64  `json:"exp"`
	Iat    int64  `json:"iat"`
}

type contextKey string

const UserContextKey contextKey = "user"

type SystemUser struct {
	Username string
	IsRoot   bool
	HomeDir  string
}

func generateToken(username string, isRoot bool, secret string) (string, error) {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))

	claims := tokenClaims{
		UserID: username,
		Root:   isRoot,
		Exp:    time.Now().Add(24 * time.Hour).Unix(),
		Iat:    time.Now().Unix(),
	}
	claimsJSON, _ := json.Marshal(claims)
	payload := base64.RawURLEncoding.EncodeToString(claimsJSON)

	signingInput := header + "." + payload
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signingInput))
	signature := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))

	return signingInput + "." + signature, nil
}

func validateToken(tokenStr, secret string) (*tokenClaims, error) {
	parts := strings.Split(tokenStr, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid token format")
	}

	signingInput := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signingInput))
	expectedSig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))

	if !hmac.Equal([]byte(parts[2]), []byte(expectedSig)) {
		return nil, fmt.Errorf("invalid token signature")
	}

	claimsJSON, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("invalid token payload")
	}

	var claims tokenClaims
	if err := json.Unmarshal(claimsJSON, &claims); err != nil {
		return nil, fmt.Errorf("invalid token claims")
	}

	if time.Now().Unix() > claims.Exp {
		return nil, fmt.Errorf("token expired")
	}

	return &claims, nil
}

func (h *Handler) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/auth/") {
			next.ServeHTTP(w, r)
			return
		}

		authHeader := r.Header.Get("Authorization")
		tokenStr := ""
		if strings.HasPrefix(authHeader, "Bearer ") {
			tokenStr = strings.TrimPrefix(authHeader, "Bearer ")
		} else {
			tokenStr = r.URL.Query().Get("token")
		}
		if tokenStr == "" {
			respondError(w, http.StatusUnauthorized, "Token requerido")
			return
		}
		claims, err := validateToken(tokenStr, h.Config.JWTSecret)
		if err != nil {
			respondError(w, http.StatusUnauthorized, "Token inválido: "+err.Error())
			return
		}

		user := SystemUser{
			Username: claims.UserID,
			IsRoot:   claims.Root,
			HomeDir:  "/home/" + claims.UserID,
		}

		ctx := context.WithValue(r.Context(), UserContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func GetUserFromContext(r *http.Request) SystemUser {
	if user, ok := r.Context().Value(UserContextKey).(SystemUser); ok {
		return user
	}
	return SystemUser{}
}

func authenticateSystemUser(username, password string) (bool, error) {
	shadowFile, err := os.Open("/etc/shadow")
	if err != nil {
		return false, fmt.Errorf("no se pudo acceder a /etc/shadow (se requieren permisos root)")
	}
	defer shadowFile.Close()

	scanner := bufio.NewScanner(shadowFile)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Split(line, ":")
		if len(parts) < 2 {
			continue
		}
		if parts[0] != username {
			continue
		}
		hash := parts[1]
		if hash == "" || hash == "!" || hash == "*" {
			return false, fmt.Errorf("credenciales inválidas")
		}
		return verifyPassword(password, hash)
	}

	return false, fmt.Errorf("credenciales inválidas")
}

func verifyPassword(password, hash string) (bool, error) {
	if strings.HasPrefix(hash, "$6$") {
		return verifyWithAlgo("6", password, hash)
	} else if strings.HasPrefix(hash, "$5$") {
		return verifyWithAlgo("5", password, hash)
	} else if strings.HasPrefix(hash, "$1$") {
		return verifyWithAlgo("1", password, hash)
	}
	return false, fmt.Errorf("formato de hash no soportado")
}

func verifyWithAlgo(algo, password, fullHash string) (bool, error) {
	parts := strings.Split(fullHash, "$")
	if len(parts) < 4 {
		return false, fmt.Errorf("hash malformado")
	}
	salt := parts[2]

	cmd := exec.Command("openssl", "passwd", "-"+algo, "-salt", salt, password)
	out, err := cmd.Output()
	if err != nil {
		return false, fmt.Errorf("error verificando contraseña")
	}

	computed := strings.TrimSpace(string(out))
	return computed == fullHash, nil
}

func isRootUser(username string) bool {
	return username == "root"
}

func isInWheelGroup(username string) bool {
	cmd := exec.Command("groups", username)
	out, err := cmd.Output()
	if err != nil {
		return false
	}
	groups := strings.TrimSpace(string(out))
	return strings.Contains(groups, "wheel") || strings.Contains(groups, "sudo")
}

func hasRootAccess(username string) bool {
	return isRootUser(username) || isInWheelGroup(username)
}

func ParseInt(s string) int {
	i, _ := strconv.Atoi(s)
	return i
}
