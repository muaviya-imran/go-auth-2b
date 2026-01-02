package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"go-auth/models"
	"go-auth/services"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	userService       *services.UserService
	walletService     *services.WalletService
	sessionService    *services.SessionService
	jwtService        *services.JWTService
	web3Service       *services.Web3Service
	googleOAuthService *services.GoogleOAuthService
}

func NewAuthHandler(userService *services.UserService, walletService *services.WalletService,
	sessionService *services.SessionService, jwtService *services.JWTService, web3Service *services.Web3Service,
	googleOAuthService *services.GoogleOAuthService) *AuthHandler {
	return &AuthHandler{
		userService:        userService,
		walletService:      walletService,
		sessionService:     sessionService,
		jwtService:         jwtService,
		web3Service:        web3Service,
		googleOAuthService: googleOAuthService,
	}
}

// Google OAuth handlers
func (h *AuthHandler) GoogleLogin(c *gin.Context) {
	// Generate state parameter for CSRF protection
	state, err := generateRandomString(32)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate state"})
		return
	}

	// Store state in session/cookie for verification
	c.SetCookie("oauth_state", state, 300, "/", "", false, true) // 5 minutes

	// Get Google OAuth URL
	authURL := h.googleOAuthService.GetAuthURL(state)
	c.JSON(http.StatusOK, gin.H{"auth_url": authURL})
}

func (h *AuthHandler) GoogleCallback(c *gin.Context) {
	// Verify state parameter
	state := c.Query("state")
	storedState, err := c.Cookie("oauth_state")
	if err != nil || state != storedState {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid state parameter"})
		return
	}

	// Clear the state cookie
	c.SetCookie("oauth_state", "", -1, "/", "", false, true)

	// Get authorization code
	code := c.Query("code")
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Authorization code not provided"})
		return
	}

	// Exchange code for token
	token, err := h.googleOAuthService.ExchangeCode(code)
	if err != nil {
		log.Printf("Failed to exchange code: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to exchange authorization code"})
		return
	}

	// Get user info from Google
	googleUser, err := h.googleOAuthService.GetUserInfo(token)
	if err != nil {
		log.Printf("Failed to get user info: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user information"})
		return
	}

	// Find or create user
	user, err := h.userService.GetOrCreateGoogleUser(googleUser)
	if err != nil {
		log.Printf("Failed to get or create Google user: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process Google login: " + err.Error()})
		return
	}

	// Create session
	session, err := h.sessionService.CreateSession(user.ID, models.AuthMethodGoogle)
	if err != nil {
		log.Printf("Failed to create session: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create session"})
		return
	}

	// Generate JWT token
	jwtToken, err := h.jwtService.GenerateToken(session)
	if err != nil {
		log.Printf("Failed to generate token: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":           "Google login successful",
		"token":             jwtToken,
		"user_id":           user.ID,
		"auth_method":       session.AuthMethod,
		"is_authenticated":  session.IsAuthenticated,
		"profile_complete":  session.ProfileComplete,
		"email_verified":    user.EmailVerified,
		"name":              user.Name,
		"picture":           user.Picture,
	})
}

// Helper function to generate random string for state parameter
func generateRandomString(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
		return
	}

	if req.Email == "" || req.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email and password are required"})
		return
	}

	user, err := h.userService.CreateUser(req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "User already exists or creation failed"})
		return
	}

	session, err := h.sessionService.CreateSession(user.ID, models.AuthMethodEmail)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create session"})
		return
	}

	token, err := h.jwtService.GenerateToken(session)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":           "User registered successfully",
		"token":             token,
		"user_id":           user.ID,
		"auth_method":       session.AuthMethod,
		"is_authenticated":  session.IsAuthenticated,
		"profile_complete":  session.ProfileComplete,
		"email_verified":    user.EmailVerified,
	})
}

func (h *AuthHandler) LoginEmail(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
		return
	}

	user, err := h.userService.GetUserByEmail(req.Email)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	if !h.userService.VerifyPassword(user, req.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	session, err := h.sessionService.CreateSession(user.ID, models.AuthMethodEmail)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create session"})
		return
	}

	token, err := h.jwtService.GenerateToken(session)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":           "Login successful",
		"token":             token,
		"user_id":           user.ID,
		"auth_method":       session.AuthMethod,
		"is_authenticated":  session.IsAuthenticated,
		"profile_complete":  session.ProfileComplete,
		"email_verified":    user.EmailVerified,
	})
}

func (h *AuthHandler) LoginWallet(c *gin.Context) {
	var req models.WalletLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
		return
	}

	if req.WalletAddress == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Wallet address is required"})
		return
	}

	// Validate Ethereum address format
	if !h.web3Service.IsValidEthereumAddress(req.WalletAddress) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Ethereum address format"})
		return
	}

	// Normalize the wallet address
	normalizedAddress := h.web3Service.NormalizeAddress(req.WalletAddress)

	// Verify signature if provided (MetaMask login)
	if req.Signature != "" && req.Message != "" && req.Signature != "manual_entry" {
		isValid, err := h.web3Service.VerifySignature(normalizedAddress, req.Message, req.Signature)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to verify signature: " + err.Error()})
			return
		}
		if !isValid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid signature"})
			return
		}
	}

	// Get or create user by wallet
	user, err := h.walletService.GetOrCreateUserByWallet(normalizedAddress, "ethereum")
	if err != nil {
		log.Printf("Wallet login error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process wallet login: " + err.Error()})
		return
	}

	// Determine auth method based on user's profile completeness
	authMethod := models.AuthMethodWallet
	if user.Email != nil && user.EmailVerified {
		authMethod = models.AuthMethodHybrid
	}

	session, err := h.sessionService.CreateSession(user.ID, authMethod)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create session"})
		return
	}

	token, err := h.jwtService.GenerateToken(session)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":           "Wallet login successful",
		"token":             token,
		"user_id":           user.ID,
		"auth_method":       session.AuthMethod,
		"is_authenticated":  session.IsAuthenticated,
		"profile_complete":  session.ProfileComplete,
		"email_verified":    user.EmailVerified,
		"has_email":         user.Email != nil,
		"wallet_verified":   req.Signature != "" && req.Signature != "manual_entry",
	})
}

func (h *AuthHandler) BindWallet(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req models.WalletLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
		return
	}

	// Validate Ethereum address format
	if !h.web3Service.IsValidEthereumAddress(req.WalletAddress) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Ethereum address format"})
		return
	}

	// Normalize the wallet address
	normalizedAddress := h.web3Service.NormalizeAddress(req.WalletAddress)

	// Verify signature if provided (MetaMask binding)
	if req.Signature != "" && req.Message != "" && req.Signature != "manual_entry" {
		isValid, err := h.web3Service.VerifySignature(normalizedAddress, req.Message, req.Signature)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to verify signature: " + err.Error()})
			return
		}
		if !isValid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid signature - you must own this wallet to bind it"})
			return
		}
	}

	wallet, err := h.walletService.BindWalletToUser(userID.(int), normalizedAddress, "ethereum")
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Failed to bind wallet"})
		return
	}

	// Update session to hybrid if user has email
	sessionToken, _ := c.Get("session_token")
	user, _ := h.userService.GetUserByID(userID.(int))
	
	if user.Email != nil {
		h.sessionService.UpdateSessionStatus(sessionToken.(string), true, user.EmailVerified)
	}

	c.JSON(http.StatusOK, gin.H{
		"message":         "Wallet bound successfully",
		"wallet":          wallet,
		"wallet_verified": req.Signature != "" && req.Signature != "manual_entry",
	})
}

func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	err := h.userService.VerifyEmail(userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to verify email"})
		return
	}

	// Update session status
	sessionToken, _ := c.Get("session_token")
	h.sessionService.UpdateSessionStatus(sessionToken.(string), true, true)

	c.JSON(http.StatusOK, gin.H{
		"message": "Email verified successfully",
	})
}

func (h *AuthHandler) GetProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	user, err := h.userService.GetUserWithWallets(userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user profile"})
		return
	}

	authMethod, _ := c.Get("auth_method")
	isAuthenticated, _ := c.Get("is_authenticated")
	profileComplete, _ := c.Get("profile_complete")

	c.JSON(http.StatusOK, gin.H{
		"user":             user,
		"auth_method":      authMethod,
		"is_authenticated": isAuthenticated,
		"profile_complete": profileComplete,
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	sessionToken, exists := c.Get("session_token")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	err := h.sessionService.InvalidateSession(sessionToken.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to logout"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Logged out successfully",
	})
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	sessionToken, exists := c.Get("session_token")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	session, err := h.sessionService.GetSessionByToken(sessionToken.(string))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		return
	}

	newToken, err := h.jwtService.GenerateToken(session)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to refresh token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": newToken,
	})
}
