package api

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sndcds/uranus/app"
	"github.com/sndcds/uranus/model"
)

// TODO: Docs

func debugf(format string, args ...any) {
	if app.UranusInstance.Config.DebugLevel == 1 {
		fmt.Printf("[Uranus API debug] "+format+"\n", args...)
	}
}

func (h *ApiHandler) userUuid(gc *gin.Context) string {
	return gc.GetString("user-uuid")
}

// ParamInt extracts a URL path parameter as an integer.
// If conversion fails, returns (0, false).
func ParamInt(gc *gin.Context, name string) (int, bool) {
	paramStr := gc.Param(name)
	val, err := strconv.Atoi(paramStr)
	if err != nil {
		return 0, false
	}
	return val, true
}

// ParamIntDefault extracts a URL path parameter as an integer.
// If conversion fails or the parameter is missing, returns the provided default value.
func ParamIntDefault(gc *gin.Context, name string, defaultValue int) int {
	paramStr := gc.Param(name)
	if paramStr == "" {
		return defaultValue
	}

	val, err := strconv.Atoi(paramStr)
	if err != nil {
		return defaultValue
	}

	return val
}

// getPostFormPtr returns a *string pointing to the form value if present, or nil if not.
func getPostFormPtr(gc *gin.Context, field string) *string {
	if val, ok := gc.GetPostForm(field); ok {
		return &val
	}
	return nil
}

// getPostFormIntPtr returns a *int from a form field if present and valid.
// Returns nil if field is missing, empty, or zero.
func getPostFormIntPtr(gc *gin.Context, field string) (*int, error) {
	valStr := gc.PostForm(field)
	if valStr == "" {
		return nil, nil
	}
	val, err := strconv.Atoi(valStr)
	if err != nil {
		return nil, fmt.Errorf("invalid %s: %v", field, err)
	}
	if val == 0 {
		return nil, nil // treat 0 as "not set"
	}
	return &val, nil
}

func getPostFormFloatPtr(gc *gin.Context, key string) (*float64, error) {
	val := strings.TrimSpace(gc.PostForm(key))
	if val == "" {
		return nil, nil
	}
	// allow both "," and "." as decimal separator
	val = strings.ReplaceAll(val, ",", ".")
	f, err := strconv.ParseFloat(val, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid %s: %q", key, gc.PostForm(key))
	}
	return &f, nil
}

// GetRequestParam attempts to retrieve a parameter value from the Gin context.
//
// It first checks for a query parameter with the given name (e.g., /endpoint?name=value).
// If the query parameter is not present, it then checks the POST form body for the same parameter.
// If neither is found, or if the form parameter is an empty string, it returns false.
//
// Parameters:
//   - gc: the *gin.Context containing the HTTP request context.
//   - name: the name of the parameter to retrieve.
//
// Returns:
//   - string: the value of the parameter, if found.
//   - bool: true if the parameter was found in either query or form data and is non-empty; false otherwise.
func GetRequestParam(gc *gin.Context, name string) (string, bool) {
	if val, exists := gc.GetQuery(name); exists {
		return val, true
	}
	if val, exists := gc.GetPostForm(name); exists {
		return val, true
	}
	return "", false
}

func GetRequestParamWithDefault(gc *gin.Context, name string, defaultValue string) (string, bool) {
	if val, exists := GetRequestParam(gc, name); exists {
		return val, true
	}

	return defaultValue, false
}

func GetQueryInt(gc *gin.Context, name string) (*int, error) {
	valueStr, exists := gc.GetQuery(name)
	if !exists {
		return nil, nil
	}

	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return nil, fmt.Errorf("invalid %s: %s", name, valueStr)
	}

	return &value, nil
}

func GetQueryInt64(gc *gin.Context, name string) (*int64, error) {
	valueStr, exists := gc.GetQuery(name)
	if !exists {
		return nil, nil
	}

	value, err := strconv.ParseInt(valueStr, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid %s: %s", name, valueStr)
	}

	return &value, nil
}

func GetRequestIntDefault(gc *gin.Context, name string, defaultValue int) int {
	val, exists := gc.GetQuery(name)
	if !exists {
		val = gc.PostForm(name)
		if val == "" {
			return defaultValue
		}
	}

	i, err := strconv.Atoi(val)
	if err != nil {
		return defaultValue
	}

	return i
}

func GetRequestFloat64(gc *gin.Context, name string) (*float64, bool) {
	val, exists := gc.GetQuery(name)
	if !exists {
		val = gc.PostForm(name)
		if val == "" {
			return nil, false
		}
	}

	f, err := strconv.ParseFloat(val, 64)
	if err != nil {
		return nil, false
	}

	return &f, true
}

func GetRequestBBox(gc *gin.Context, name string) (model.BBox, bool, error) {
	var bbox model.BBox

	value, exists := GetRequestParam(gc, name)
	if !exists {
		return bbox, false, nil
	}

	parts := strings.Split(value, ",")
	if len(parts) != 4 {
		return bbox, false, fmt.Errorf(
			"%s must contain four comma-separated values: min_lon,min_lat,max_lon,max_lat",
			name,
		)
	}

	coordinates := make([]float64, 4)
	for i, part := range parts {
		coordinate, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil {
			return bbox, false, fmt.Errorf("invalid %s coordinate: %q", name, part)
		}
		coordinates[i] = coordinate
	}

	bbox = model.BBox{
		MinLon: coordinates[0],
		MinLat: coordinates[1],
		MaxLon: coordinates[2],
		MaxLat: coordinates[3],
	}

	if bbox.MinLon < -180 || bbox.MinLon > 180 ||
		bbox.MaxLon < -180 || bbox.MaxLon > 180 ||
		bbox.MinLat < -90 || bbox.MinLat > 90 ||
		bbox.MaxLat < -90 || bbox.MaxLat > 90 ||
		bbox.MinLon >= bbox.MaxLon ||
		bbox.MinLat >= bbox.MaxLat {
		return model.BBox{}, false, fmt.Errorf("invalid bounding box coordinates")
	}

	return bbox, true, nil
}

// Get the Authorization header
func UseUuidFromAccessToken(gc *gin.Context) string {
	authHeader := gc.GetHeader("Authorization")
	if authHeader == "" {
		return ""
	}

	// Expect header format: "Bearer <token>"
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		return ""
	}
	accessToken := parts[1]

	claims, err := app.ParseJWT(accessToken)
	if err != nil || claims.TokenType != app.AccessTokenType || !app.ValidUuid(claims.UserUuid) {
		return ""
	}

	return claims.UserUuid
}

const dummyPasswordHash = "$2a$12$wGf6R8t2pFzq9yQmYv8y1u8y0v7E4Qv9ZJ8tQ6lH5E8QK3yQyZCwK"

// VerifyUserPassword reads password from request body, validates it against user.uuis.
// Returns true if password is valid, or writes JSON error response to context and returns false.
func (h *ApiHandler) VerifyUserPassword(gc *gin.Context, userUuid string) error {
	var body struct {
		Password string `json:"password"`
	}

	if err := gc.ShouldBindJSON(&body); err != nil {
		return errors.New("invalid request body")
	}

	if body.Password == "" {
		return errors.New("password is required")
	}

	var passwordHash string
	query := fmt.Sprintf(`SELECT password_hash FROM %s.user WHERE uuid = $1::uuid`, h.DbSchema)
	err := h.DbPool.QueryRow(gc.Request.Context(), query, userUuid).Scan(&passwordHash)
	if err != nil {
		return errors.New("failed to verify password")
	}

	if app.ComparePasswords(passwordHash, body.Password) != nil {
		return errors.New("(invalid password")
	}

	return nil
}

func IsEventReleaseStatus(fieldName string, value *string) (bool, error) {
	return ValidateEnum(fieldName, value,
		"draft", "review", "released", "cancelled", "deferred", "rescheduled",
	)
}

// ValidateEnum checks if val is one of allowed values. Returns an error message if invalid, else empty string.
func ValidateEnum(fieldName string, value *string, allowed ...string) (bool, error) {
	if value == nil {
		return false, errors.New("value must be != nil")
	}

	allowedSet := make(map[string]struct{}, len(allowed))
	for _, v := range allowed {
		allowedSet[v] = struct{}{}
	}

	if _, ok := allowedSet[*value]; !ok {
		return false, fmt.Errorf("%s must be one of %v", fieldName, allowed)
	}

	return true, nil
}

func BuildDateSlug(startDate, startTime string) string {
	if len(startDate) < 10 || len(startTime) < 5 {
		return ""
	}
	return startDate[0:4] +
		startDate[5:7] +
		startDate[8:10] +
		startTime[0:2] +
		startTime[3:5]
}
