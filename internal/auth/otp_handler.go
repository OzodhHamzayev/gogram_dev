package auth

import (
	"errors"
	"gogram/internal/otp"
	"gogram/internal/platform/httpx"
	"log/slog"
	"net/http"
)

func (h *Handler) OTPStart(w http.ResponseWriter, r *http.Request) {
	var startOTPRequest struct {
		Email string `json:"email"`
	}

	if err := httpx.DecodeJSON(w, r, &startOTPRequest); err != nil {
		return
	}

	if err := h.OTP.Start(r.Context(), startOTPRequest.Email); err != nil {
		writeOTPError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) OTPVerify(w http.ResponseWriter, r *http.Request) {
	var verifyOTPRequest struct {
		Email string `json:"email"`
		Code  string `json:"code"`
	}

	if err := httpx.DecodeJSON(w, r, &verifyOTPRequest); err != nil {
		return
	}	

	email, err := h.OTP.Verify(r.Context(), verifyOTPRequest.Email, verifyOTPRequest.Code)
	if err != nil {
		writeOTPError(w, err)
		return
	}

	id, err := h.Users.FindOrCreateByEmail(r.Context(), email)
	if err != nil {
		slog.Error("find or create user by email failed", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL", "Login failed.")
		return
	}
	if err := h.createSession(w, r, id); err != nil {
		slog.Error("failed to create session", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL", "Login failed.")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func writeOTPError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, otp.ErrInvalidEmail):
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_EMAIL", "Invalid email address.")
	case errors.Is(err, otp.ErrInvalidCode):
		httpx.WriteError(w, http.StatusUnauthorized, "INVALID_CODE", "Invalid or expired code.")
	case errors.Is(err, otp.ErrTooSoon):
		httpx.WriteError(w, http.StatusTooManyRequests, "OTP_TOO_SOON", "Code requested too often.")
	case errors.Is(err, otp.ErrTooManyAttempts):
		httpx.WriteError(w, http.StatusTooManyRequests, "TOO_MANY_ATTEMPTS", "Too many attempts, request a new code.")
	default:
		slog.Error("otp request failed", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL", "Internal server error.")
	}
}
