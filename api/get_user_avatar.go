package api

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
)

// GetUserAvatar serves a user's profile image in the requested size.
//
// Purpose:
//   - Returns the user's profile image in WebP format.
//   - Supports image sizes of 64, 128, 256, and 512 pixels.
//   - Defaults to 256 pixels when no size is specified.
//   - Returns an error if the requested image is unavailable.
//
// Status: Active
// Tested: Verified
func (h *ApiHandler) GetUserAvatar(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "get-user-avatar")
	size := ParamIntDefault(gc, "size", 256)

	userUuid, ok := apiRequest.RequiredParam(gc, "userUuid")
	if !ok {
		return
	}

	if size != 64 && size != 128 && size != 256 && size != 512 {
		apiRequest.Error(http.StatusBadRequest, "invalid image size (must be 64, 128, 256, or 512)")
		return
	}

	imageDir := app.UranusInstance.Config.ProfileImageDir
	imagePath := filepath.Join(imageDir, fmt.Sprintf("profile_img_%s_%d.webp", userUuid, size))

	debugf("imagePath: %s", imagePath)

	file, err := os.Open(imagePath)
	if err != nil {
		if os.IsNotExist(err) {
			apiRequest.Error(http.StatusNotFound, "image not found")
		} else {
			apiRequest.Error(http.StatusInternalServerError, "failed to open image")
		}
		return
	}
	defer file.Close()

	gc.Header("Content-Type", "image/webp")
	if _, err := io.Copy(gc.Writer, file); err != nil {
		gc.JSON(http.StatusInternalServerError, gin.H{"error": "failed to serve image"})
		return
	}
}
