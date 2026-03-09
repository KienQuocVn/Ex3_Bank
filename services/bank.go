package services

import (
	"Bank/models"
	"fmt"
)

func UpdateAccount(username, newPassword string) error {
	accounts := LoadAccounts()

	for i := range accounts {
		if accounts[i].Username == username {
			accounts[i].Password = newPassword
			return SaveAccounts(accounts)
		}
	}
	return fmt.Errorf("khong tim thay tai khoan [%s]", username)
}

func Deposit(username string, amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("so tien nap phai lon hon 0")
	}

	accounts := LoadAccounts()

	for i := range accounts {
		if accounts[i].Username == username {
			accounts[i].Balance += amount
			err := SaveAccounts(accounts)
			if err != nil {
				return err
			}
			fmt.Printf("Nap tien thanh cong! So du hien tai: %.2f VND\n", accounts[i].Balance)
			return nil
		}
	}
	return fmt.Errorf("khong tim thay tai khoan [%s]", username)
}

func Withdraw(username string, amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("so tien rut phai lon hon 0")
	}

	accounts := LoadAccounts()

	for i := range accounts {
		if accounts[i].Username == username {
			if accounts[i].Balance < amount {
				return fmt.Errorf("so du khong du (hien co: %.2f VND)", accounts[i].Balance)
			}
			accounts[i].Balance -= amount
			err := SaveAccounts(accounts)
			if err != nil {
				return err
			}
			fmt.Printf("Rut tien thanh cong! So du hien tai: %.2f VND\n", accounts[i].Balance)
			return nil
		}
	}
	return fmt.Errorf("khong tim thay tai khoan [%s]", username)
}

func Transfer(fromUsername, toUsername string, amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("so tien chuyen phai lon hon 0")
	}
	if fromUsername == toUsername {
		return fmt.Errorf("khong the chuyen tien cho chinh minh")
	}

	accounts := LoadAccounts()

	fromIndex := -1
	toIndex := -1

	for i := range accounts {
		if accounts[i].Username == fromUsername {
			fromIndex = i
		}
		if accounts[i].Username == toUsername {
			toIndex = i
		}
	}

	if fromIndex == -1 {
		return fmt.Errorf("khong tim thay tai khoan nguon [%s]", fromUsername)
	}
	if toIndex == -1 {
		return fmt.Errorf("khong tim thay tai khoan dich [%s]", toUsername)
	}
	if accounts[fromIndex].Balance < amount {
		return fmt.Errorf("so du khong du (hien co: %.2f VND)", accounts[fromIndex].Balance)
	}

	accounts[fromIndex].Balance -= amount
	accounts[toIndex].Balance += amount

	err := SaveAccounts(accounts)
	if err != nil {
		return err
	}

	fmt.Printf("Chuyen tien thanh cong!\n")
	fmt.Printf("  Tu [%s]: so du con %.2f VND\n", fromUsername, accounts[fromIndex].Balance)
	fmt.Printf("  Den [%s]: so du hien %.2f VND\n", toUsername, accounts[toIndex].Balance)
	return nil
}

func GetBalance(username string) (float64, error) {
	accounts := LoadAccounts()
	for _, acc := range accounts {
		if acc.Username == username {
			return acc.Balance, nil
		}
	}
	return 0, fmt.Errorf("khong tim thay tai khoan [%s]", username)
}

func GetAllAccounts() []models.Account {
	return LoadAccounts()
}