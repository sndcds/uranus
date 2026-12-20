package app

import (
	"fmt"

	"github.com/golang-jwt/jwt/v5"
)

// TODO: Review code

func Debugf(format string, args ...any) {
	if UranusInstance.Config.DebugLevel == 1 {
		fmt.Printf("[Uranus API debug] "+format+"\n", args...)
	}
}

// Claims struct for JWT
type Claims struct {
	UserUuid  string `json:"user_uuid"`
	TokenType string `json:"token_type"`
	jwt.RegisteredClaims
}

// FilterNilMap removes nil values from a single map
func FilterNilMap[T ~map[string]interface{}](data T) T {
	filtered := make(T)
	for k, v := range data {
		if v != nil {
			filtered[k] = v
		}
	}
	return filtered
}
