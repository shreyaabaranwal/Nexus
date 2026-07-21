package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"time"

	"github.com/shreyaabaranwal/nexus/internal/auth"
	"github.com/shreyaabaranwal/nexus/internal/organization"
	"github.com/shreyaabaranwal/nexus/internal/user"
)

type UserHandler struct {
	Users user.Store
	Orgs  organization.Store
}

type signupRequest struct {
	Email          string `json:"email"`
	Password       string `json:"password"`
	OrganizationID string `json:"organization_id"`
}

type authResponse struct {
	Token string `json:"token"`
	User  struct {
		ID    string `json:"id"`
		Email string `json:"email"`
		Role  string `json:"role"`
	} `json:"user"`
}

// Signup handles POST /v1/auth/signup. Deliberately NOT behind the
// authenticated middleware group (see router.go) — a brand new user
// obviously doesn't have credentials yet. Every new signup gets
// RoleAgent by default, not RoleAdmin — granting admin requires an
// existing admin to explicitly elevate the account (not implemented
// yet, a known follow-up), which prevents any self-registered account
// from silently getting full access.
func (h *UserHandler) Signup(w http.ResponseWriter, r *http.Request) {
	var req signupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Email == "" || req.Password == "" || req.OrganizationID == "" {
		writeError(w, http.StatusBadRequest, "email, password, and organization_id are required")
		return
	}
	if len(req.Password) < 8 {
		writeError(w, http.StatusBadRequest, "password must be at least 8 characters")
		return
	}

	if _, err := h.Orgs.Get(r.Context(), req.OrganizationID); err != nil {
		writeError(w, http.StatusBadRequest, "organization does not exist")
		return
	}

	if _, err := h.Users.GetByEmail(r.Context(), req.Email); err == nil {
		writeError(w, http.StatusConflict, "an account with this email already exists")
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to process password")
		return
	}

	newUser := &user.User{
		ID:             generateUserID(),
		OrganizationID: req.OrganizationID,
		Email:          req.Email,
		PasswordHash:   hash,
		Role:           auth.RoleAgent,
		CreatedAt:      time.Now(),
	}

	if err := h.Users.Create(r.Context(), newUser); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create account")
		return
	}

	token, err := auth.IssueSessionToken(newUser.ID, newUser.OrganizationID, newUser.Role)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to issue session")
		return
	}

	resp := authResponse{Token: token}
	resp.User.ID = newUser.ID
	resp.User.Email = newUser.Email
	resp.User.Role = string(newUser.Role)

	writeJSON(w, http.StatusCreated, resp)
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Login handles POST /v1/auth/login. Returns the exact same generic
// error for "no such email" and "wrong password" — same principle as
// auth.Verify for API keys: distinguishing the two in the response
// would let an attacker enumerate valid email addresses by observing
// which error they get back.
func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	u, err := h.Users.GetByEmail(r.Context(), req.Email)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	if !auth.CheckPassword(u.PasswordHash, req.Password) {
		writeError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	token, err := auth.IssueSessionToken(u.ID, u.OrganizationID, u.Role)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to issue session")
		return
	}

	resp := authResponse{Token: token}
	resp.User.ID = u.ID
	resp.User.Email = u.Email
	resp.User.Role = string(u.Role)

	writeJSON(w, http.StatusOK, resp)
}

func generateUserID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "user_unknown"
	}
	return "user_" + hex.EncodeToString(b)
}