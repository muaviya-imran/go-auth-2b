package services

import (
	"database/sql"
	"fmt"
	"go-auth/models"
)

type WalletService struct {
	db *sql.DB
}

func NewWalletService(db *sql.DB) *WalletService {
	return &WalletService{db: db}
}

func (w *WalletService) CreateWallet(userID int, walletAddress, walletType string) (*models.Wallet, error) {
	// Check if wallet already exists
	existingWallet, _ := w.GetWalletByAddress(walletAddress)
	if existingWallet != nil {
		return nil, fmt.Errorf("wallet address already exists")
	}

	// Check if this is the user's first wallet to set as primary
	isPrimary := w.isFirstWalletForUser(userID)

	wallet := &models.Wallet{
		UserID:        userID,
		WalletAddress: walletAddress,
		WalletType:    walletType,
		IsPrimary:     isPrimary,
	}

	query := `
		INSERT INTO wallets (user_id, wallet_address, wallet_type, is_primary)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at`

	err := w.db.QueryRow(query, wallet.UserID, wallet.WalletAddress,
		wallet.WalletType, wallet.IsPrimary).
		Scan(&wallet.ID, &wallet.CreatedAt, &wallet.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to create wallet: %w", err)
	}

	return wallet, nil
}

func (w *WalletService) GetWalletByAddress(address string) (*models.Wallet, error) {
	wallet := &models.Wallet{}
	query := `
		SELECT id, user_id, wallet_address, wallet_type, is_primary, created_at, updated_at
		FROM wallets WHERE wallet_address = $1`

	err := w.db.QueryRow(query, address).Scan(
		&wallet.ID, &wallet.UserID, &wallet.WalletAddress, &wallet.WalletType,
		&wallet.IsPrimary, &wallet.CreatedAt, &wallet.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("wallet not found")
		}
		return nil, fmt.Errorf("failed to get wallet: %w", err)
	}

	return wallet, nil
}

func (w *WalletService) GetUserByWalletAddress(address string) (*models.User, error) {
	wallet, err := w.GetWalletByAddress(address)
	if err != nil {
		return nil, err
	}

	userService := NewUserService(w.db)
	return userService.GetUserByID(wallet.UserID)
}

func (w *WalletService) BindWalletToUser(userID int, walletAddress, walletType string) (*models.Wallet, error) {
	// Check if wallet is already bound to another user
	existingWallet, _ := w.GetWalletByAddress(walletAddress)
	if existingWallet != nil && existingWallet.UserID != userID {
		return nil, fmt.Errorf("wallet is already bound to another user")
	}

	if existingWallet != nil && existingWallet.UserID == userID {
		return existingWallet, nil // Already bound to this user
	}

	return w.CreateWallet(userID, walletAddress, walletType)
}

func (w *WalletService) SetPrimaryWallet(userID int, walletID int) error {
	tx, err := w.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Remove primary status from all user's wallets
	_, err = tx.Exec(`UPDATE wallets SET is_primary = false WHERE user_id = $1`, userID)
	if err != nil {
		return fmt.Errorf("failed to remove primary status: %w", err)
	}

	// Set the specified wallet as primary
	_, err = tx.Exec(`UPDATE wallets SET is_primary = true WHERE id = $1 AND user_id = $2`, walletID, userID)
	if err != nil {
		return fmt.Errorf("failed to set primary wallet: %w", err)
	}

	return tx.Commit()
}

func (w *WalletService) GetOrCreateUserByWallet(walletAddress, walletType string) (*models.User, error) {
	// Try to find existing user by wallet
	user, err := w.GetUserByWalletAddress(walletAddress)
	if err == nil {
		return user, nil
	}
	
	// Start transaction
	tx, err := w.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Create user without email
	query := `INSERT INTO users DEFAULT VALUES RETURNING id, email_verified, created_at, updated_at`
	user = &models.User{}
	err = tx.QueryRow(query).Scan(&user.ID, &user.EmailVerified, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Create wallet for the user
	walletQuery := `
		INSERT INTO wallets (user_id, wallet_address, wallet_type, is_primary)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at`
	
	wallet := &models.Wallet{
		UserID:        user.ID,
		WalletAddress: walletAddress,
		WalletType:    walletType,
		IsPrimary:     true,
	}

	err = tx.QueryRow(walletQuery, wallet.UserID, wallet.WalletAddress, wallet.WalletType, wallet.IsPrimary).
		Scan(&wallet.ID, &wallet.CreatedAt, &wallet.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create wallet: %w", err)
	}

	err = tx.Commit()
	if err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	user.Wallets = []models.Wallet{*wallet}
	return user, nil
}

func (w *WalletService) isFirstWalletForUser(userID int) bool {
	var count int
	query := `SELECT COUNT(*) FROM wallets WHERE user_id = $1`
	w.db.QueryRow(query, userID).Scan(&count)
	return count == 0
}
