package main

import (
	"Bank/services"
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var reader = bufio.NewReader(os.Stdin)
var currentUser string

func readLine(prompt string) string {
	fmt.Print(prompt)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

func readFloat(prompt string) (float64, error) {
	input := readLine(prompt)
	return strconv.ParseFloat(input, 64)
}

func showMainMenu() {
	fmt.Println("\n-----------------------------")
	fmt.Println("       BANK MANAGEMENT")
	fmt.Println("-----------------------------")
	fmt.Println("  1. Dang nhap")
	fmt.Println("  2. Dang ky")
	fmt.Println("  0. Thoat")
	fmt.Println("-----------------------------")
}

func showBankMenu() {
	fmt.Println("\n-----------------------------")
	fmt.Printf("  Xin chao: %s\n", currentUser)
	fmt.Println("-----------------------------")
	fmt.Println("  1. Xem so du")
	fmt.Println("  2. Nap tien")
	fmt.Println("  3. Rut tien")
	fmt.Println("  4. Chuyen tien")
	fmt.Println("  5. Doi mat khau")
	fmt.Println("  6. Xem danh sach tai khoan")
	fmt.Println("  0. Dang xuat")
	fmt.Println("-----------------------------")
}

func handleRegister() {
	fmt.Println("\n--- DANG KY TAI KHOAN ---")
	username := readLine("Ten dang nhap: ")
	password := readLine("Mat khau: ")

	if err := services.Register(username, password); err != nil {
		fmt.Println("Loi:", err)
		return
	}
	fmt.Printf("Dang ky thanh cong! Tai khoan [%s] da duoc tao.\n", username)
}

func handleLogin() bool {
	fmt.Println("\n--- DANG NHAP ---")
	username := readLine("Ten dang nhap: ")
	password := readLine("Mat khau: ")

	account := services.Login(username, password)
	if account == nil {
		fmt.Println("Sai ten dang nhap hoac mat khau!")
		return false
	}

	currentUser = account.Username
	fmt.Printf("Dang nhap thanh cong! Xin chao %s.\n", currentUser)
	return true
}

func handleBankMenu() {
	for {
		showBankMenu()
		choice := readLine("Chon chuc nang: ")

		switch choice {
		case "1":
			balance, err := services.GetBalance(currentUser)
			if err != nil {
				fmt.Println("Loi:", err)
			} else {
				fmt.Printf("So du tai khoan [%s]: %.2f VND\n", currentUser, balance)
			}

		case "2":
			amount, err := readFloat("So tien nap (VND): ")
			if err != nil {
				fmt.Println("So tien khong hop le!")
				continue
			}
			if err := services.Deposit(currentUser, amount); err != nil {
				fmt.Println("Loi:", err)
			}

		case "3":
			amount, err := readFloat("So tien rut (VND): ")
			if err != nil {
				fmt.Println("So tien khong hop le!")
				continue
			}
			if err := services.Withdraw(currentUser, amount); err != nil {
				fmt.Println("Loi:", err)
			}

		case "4":
			toUser := readLine("Chuyen den tai khoan: ")
			amount, err := readFloat("So tien chuyen (VND): ")
			if err != nil {
				fmt.Println("So tien khong hop le!")
				continue
			}
			if err := services.Transfer(currentUser, toUser, amount); err != nil {
				fmt.Println("Loi:", err)
			}

		case "5":
			newPassword := readLine("Mat khau moi: ")
			if err := services.UpdateAccount(currentUser, newPassword); err != nil {
				fmt.Println("Loi:", err)
			} else {
				fmt.Println("Doi mat khau thanh cong!")
			}

		case "6":
			accounts := services.GetAllAccounts()
			fmt.Println("\n-----------------------------------------")
			fmt.Printf("| %-15s | %-15s |\n", "Ten tai khoan", "So du (VND)")
			fmt.Println("-----------------------------------------")
			for _, acc := range accounts {
				fmt.Printf("| %-15s | %15.2f |\n", acc.Username, acc.Balance)
			}
			fmt.Println("-----------------------------------------")

		case "0":
			fmt.Printf("Da dang xuat tai khoan [%s].\n", currentUser)
			currentUser = ""
			return

		default:
			fmt.Println("Lua chon khong hop le!")
		}
	}
}

func main() {
	fmt.Println("Chao mung den he thong quan ly Bank!")

	for {
		showMainMenu()
		choice := readLine("Chon chuc nang: ")

		switch choice {
		case "1":
			if handleLogin() {
				handleBankMenu()
			}
		case "2":
			handleRegister()
		case "0":
			fmt.Println("Tam biet!")
			return
		default:
			fmt.Println("Lua chon khong hop le!")
		}
	}
}