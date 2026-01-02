package services

import (
	"database/sql"
	"fmt"
	"go-auth/models"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	db *sql.DB
}

func NewUserService(db *sql.DB) *UserService {
	return &UserService{db: db}
}

func (u *UserService) CreateUser(email, password string) (*models.User, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user := &models.User{
		Email:        &email,
		PasswordHash: stringPtr(string(hashedPassword)),
	}

	query := `
		INSERT INTO users (email, password_hash)
		VALUES ($1, $2)
		RETURNING id, email_verified, created_at, updated_at`

	err = u.db.QueryRow(query, user.Email, user.PasswordHash).
		Scan(&user.ID, &user.EmailVerified, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

func (u *UserService) GetUserByEmail(email string) (*models.User, error) {
	user := &models.User{}
	query := `
		SELECT id, email, password_hash, email_verified, created_at, updated_at
		FROM users WHERE email = $1`

	var emailStr, passwordHash sql.NullString
	err := u.db.QueryRow(query, email).Scan(
		&user.ID, &emailStr, &passwordHash, &user.EmailVerified,
		&user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if emailStr.Valid {
		user.Email = &emailStr.String
	}
	if passwordHash.Valid {
		user.PasswordHash = &passwordHash.String
	}

	return user, nil
}

func (u *UserService) GetUserByID(id int) (*models.User, error) {
	user := &models.User{}
	query := `
		SELECT id, email, password_hash, email_verified, created_at, updated_at
		FROM users WHERE id = $1`

	var emailStr, passwordHash sql.NullString
	err := u.db.QueryRow(query, id).Scan(
		&user.ID, &emailStr, &passwordHash, &user.EmailVerified,
		&user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if emailStr.Valid {
		user.Email = &emailStr.String
	}
	if passwordHash.Valid {
		user.PasswordHash = &passwordHash.String
	}

	return user, nil
}

func (u *UserService) VerifyPassword(user *models.User, password string) bool {
	if user.PasswordHash == nil {
		return false
	}
	err := bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(password))
	return err == nil
}

func (u *UserService) VerifyEmail(userID int) error {
	query := `UPDATE users SET email_verified = true WHERE id = $1`
	_, err := u.db.Exec(query, userID)
	if err != nil {
		return fmt.Errorf("failed to verify email: %w", err)
	}
	return nil
}

func (u *UserService) GetUserWithWallets(userID int) (*models.User, error) {
	user, err := u.GetUserByID(userID)
	if err != nil {
		return nil, err
	}

	wallets, err := u.getUserWallets(userID)
	if err != nil {
		return nil, err
	}

	user.Wallets = wallets
	return user, nil
}

func (u *UserService) getUserWallets(userID int) ([]models.Wallet, error) {
	query := `
		SELECT id, user_id, wallet_address, wallet_type, is_primary, created_at, updated_at
		FROM wallets WHERE user_id = $1 ORDER BY is_primary DESC, created_at ASC`

	rows, err := u.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user wallets: %w", err)
	}
	defer rows.Close()

	var wallets []models.Wallet
	for rows.Next() {
		var wallet models.Wallet
		err := rows.Scan(&wallet.ID, &wallet.UserID, &wallet.WalletAddress,
			&wallet.WalletType, &wallet.IsPrimary, &wallet.CreatedAt, &wallet.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan wallet: %w", err)
		}
		wallets = append(wallets, wallet)
	}

	return wallets, nil
}

func (u *UserService) GetOrCreateGoogleUser(googleUser *models.GoogleUserInfo) (*models.User, error) {
	// Try to find existing user by Google ID
	user, err := u.GetUserByGoogleID(googleUser.ID)
	if err == nil {
		// Update user info from Google
		return u.UpdateGoogleUserInfo(user, googleUser)
	}

	// Try to find existing user by email
	if googleUser.Email != "" {
		user, err := u.GetUserByEmail(googleUser.Email)
		if err == nil {
			// Link Google account to existing email user
			return u.LinkGoogleAccount(user, googleUser)
		}
	}

	// Create new user from Google info
	return u.CreateGoogleUser(googleUser)
}

func (u *UserService) GetUserByGoogleID(googleID string) (*models.User, error) {
	user := &models.User{}
	query := `
		SELECT id, email, password_hash, email_verified, google_id, google_email, 
		       name, picture, created_at, updated_at
		FROM users WHERE google_id = $1`

	var emailStr, passwordHash, googleIDStr, googleEmailStr, nameStr, pictureStr sql.NullString
	err := u.db.QueryRow(query, googleID).Scan(
		&user.ID, &emailStr, &passwordHash, &user.EmailVerified,
		&googleIDStr, &googleEmailStr, &nameStr, &pictureStr,
		&user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Set nullable fields
	if emailStr.Valid {
		user.Email = &emailStr.String
	}
	if passwordHash.Valid {
		user.PasswordHash = &passwordHash.String
	}
	if googleIDStr.Valid {
		user.GoogleID = &googleIDStr.String
	}
	if googleEmailStr.Valid {
		user.GoogleEmail = &googleEmailStr.String
	}
	if nameStr.Valid {
		user.Name = &nameStr.String
	}
	if pictureStr.Valid {
		user.Picture = &pictureStr.String
	}

	return user, nil
}

func (u *UserService) CreateGoogleUser(googleUser *models.GoogleUserInfo) (*models.User, error) {
	user := &models.User{
		Email:         &googleUser.Email,
		EmailVerified: googleUser.VerifiedEmail,
		GoogleID:      &googleUser.ID,
		GoogleEmail:   &googleUser.Email,
		Name:          &googleUser.Name,
		Picture:       &googleUser.Picture,
	}

	query := `
		INSERT INTO users (email, email_verified, google_id, google_email, name, picture)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at`

	err := u.db.QueryRow(query, user.Email, user.EmailVerified, user.GoogleID,
		user.GoogleEmail, user.Name, user.Picture).
		Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to create Google user: %w", err)
	}

	return user, nil
}

func (u *UserService) UpdateGoogleUserInfo(user *models.User, googleUser *models.GoogleUserInfo) (*models.User, error) {
	query := `
		UPDATE users 
		SET google_email = $1, name = $2, picture = $3, email_verified = $4, updated_at = NOW()
		WHERE id = $5`

	_, err := u.db.Exec(query, googleUser.Email, googleUser.Name, googleUser.Picture,
		googleUser.VerifiedEmail, user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to update Google user info: %w", err)
	}

	// Update the user object
	user.GoogleEmail = &googleUser.Email
	user.Name = &googleUser.Name
	user.Picture = &googleUser.Picture
	user.EmailVerified = googleUser.VerifiedEmail

	return user, nil
}

func (u *UserService) LinkGoogleAccount(user *models.User, googleUser *models.GoogleUserInfo) (*models.User, error) {
	query := `
		UPDATE users 
		SET google_id = $1, google_email = $2, name = $3, picture = $4, 
		    email_verified = $5, updated_at = NOW()
		WHERE id = $6`

	_, err := u.db.Exec(query, googleUser.ID, googleUser.Email, googleUser.Name,
		googleUser.Picture, googleUser.VerifiedEmail, user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to link Google account: %w", err)
	}

	// Update the user object
	user.GoogleID = &googleUser.ID
	user.GoogleEmail = &googleUser.Email
	user.Name = &googleUser.Name
	user.Picture = &googleUser.Picture
	user.EmailVerified = googleUser.VerifiedEmail

	return user, nil
}

func stringPtr(s string) *string {
	return &s
}
