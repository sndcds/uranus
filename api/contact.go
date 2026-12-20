package api

import (
	"fmt"
	"html"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	api_utils "github.com/sndcds/uranus-utils/api"
	"github.com/sndcds/uranus/app"
)

const (
	contactRateLimit  = 5
	contactRatePeriod = time.Hour
)

// TODO: Docs

func (h *ApiHandler) Contact(gc *gin.Context) {
	apiRequest := api_utils.NewRequest(gc, "contact")
	ctx := gc.Request.Context()

	var payload struct {
		Email    string `json:"email"`
		Message  string `json:"message"`
		Honeypot string `json:"website"`
	}

	if err := gc.ShouldBindJSON(&payload); err != nil {
		apiRequest.Error(http.StatusBadRequest, "invalid JSON payload")
		return
	}

	clientIP := gc.ClientIP()
	ipHash := HashIPAddress(
		clientIP,
		app.UranusInstance.Config.ContactSecret,
	)

	email := strings.ToLower(strings.TrimSpace(payload.Email))
	message := strings.TrimSpace(payload.Message)
	honeypot := strings.TrimSpace(payload.Honeypot)

	if email == "" {
		apiRequest.Required("email is required")
		return
	}

	if _, err := mail.ParseAddress(email); err != nil {
		apiRequest.Error(http.StatusBadRequest, "email is invalid")
		return
	}

	if message == "" {
		apiRequest.Required("message is required")
		return
	}

	if len(message) < app.UranusInstance.Config.ContactMessageMinLength {
		apiRequest.Error(
			http.StatusBadRequest,
			"message needs to be at least 10 characters",
		)
		return
	}

	if len(message) > app.UranusInstance.Config.ContactMessageMaxLength {
		apiRequest.Error(
			http.StatusBadRequest,
			"message is too long",
		)
		return
	}

	if honeypot != "" {
		// Do not reveal that the honeypot was triggered.
		apiRequest.SuccessNoData(
			http.StatusCreated,
			"message received successfully",
		)
		return
	}

	txErr := WithTransaction(ctx, h.DbPool, func(tx pgx.Tx) *ApiTxError {

		// Check rate limit for this IP
		ipRateLimitQuery := fmt.Sprintf(`
			SELECT COUNT(*)
			FROM %s.contact_message
			WHERE ip_hash = $1
			AND created_at >= NOW() - ($2 * INTERVAL '1 minute')
		`, h.DbSchema)

		var ipCount int64

		err := tx.QueryRow(
			ctx,
			ipRateLimitQuery,
			ipHash,
			app.UranusInstance.Config.ContactRatePeriodMinutes,
		).Scan(&ipCount)

		if err != nil {
			return TxInternalError(err)
		}

		if ipCount >= app.UranusInstance.Config.ContactRateLimit {
			return &ApiTxError{
				Code:    http.StatusTooManyRequests,
				Message: "too many contact messages",
			}
		}

		// Check rate limit for this email address
		emailRateLimitQuery := fmt.Sprintf(`
			SELECT COUNT(*)
			FROM %s.contact_message
			WHERE LOWER(email) = LOWER($1)
			AND created_at >= NOW() - ($2 * INTERVAL '1 minute')
		`, h.DbSchema)

		var emailCount int64

		err = tx.QueryRow(
			ctx,
			emailRateLimitQuery,
			email,
			app.UranusInstance.Config.ContactRatePeriodMinutes,
		).Scan(&emailCount)

		if err != nil {
			return TxInternalError(err)
		}

		if emailCount >= app.UranusInstance.Config.ContactEmailRateLimit {
			return &ApiTxError{
				Code:    http.StatusTooManyRequests,
				Message: "too many contact messages",
			}
		}

		// Store contact message
		insertQuery := fmt.Sprintf(`
		INSERT INTO %s.contact_message (
			ip_hash,
			email,
			message
		)
		VALUES (
			$1,
			$2,
			$3
		)
	`, h.DbSchema)

		_, err = tx.Exec(
			ctx,
			insertQuery,
			ipHash,
			email,
			message,
		)

		if err != nil {
			return TxInternalError(err)
		}

		return nil
	})

	if txErr != nil {
		debugf("%s, %s", apiRequest.ResponseType, txErr.Error())
		apiRequest.Error(txErr.Code, txErr.Error())
		return
	}

	// Send contact notification after the transaction committed.
	createdAt := time.Now()

	subject := "New contact message – kulturbytes"

	body := fmt.Sprintf(
		"<p>A new contact message was received.</p>"+
			"<p>Received at: %s<br>"+
			"Sender: %s</p>"+
			"<p>Message:<br>%s</p>",
		html.EscapeString(createdAt.Format(time.RFC3339)),
		html.EscapeString(email),
		strings.ReplaceAll(
			html.EscapeString(message),
			"\n",
			"<br>",
		),
	)

	go func() {
		if err := app.SendEmailWithTimeout(
			app.UranusInstance.Config.ContactEmail,
			subject,
			body,
			20*time.Second,
		); err != nil {
			debugf("failed to send contact notification: %v", err)
		}
	}()

	apiRequest.SuccessNoData(
		http.StatusCreated,
		"message received successfully",
	)
}
