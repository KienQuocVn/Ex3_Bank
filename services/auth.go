package services

import (
	"Bank/models"
	"fmt"
)

func Login(username, password string) *models.Account {
	accounts := LoadAccounts()
	for i := range accounts {
		if accounts[i].Username == username && accounts[i].Password == password {
			return &accounts[i]
		}
	}
	return nil
}

func Register(username, password string) error {
	accounts := LoadAccounts()

	for _, acc := range accounts {
		if acc.Username == username {
			return fmt.Errorf("tai khoan [%s] da ton tai", username)
		}
	}

	newAccount := models.Account{
		Username: username,
		Password: password,
		Balance:  0,
	}

	accounts = append(accounts, newAccount)
	return SaveAccounts(accounts)
}