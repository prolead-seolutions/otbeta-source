package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/otbeta/cdi-platform/internal/domain"
	"github.com/otbeta/cdi-platform/internal/infrastructure/config"
	gormpersistence "github.com/otbeta/cdi-platform/internal/infrastructure/persistence/gorm"
)

func main() {
	usernameFlag := flag.String("username", "", "Superuser username")
	emailFlag := flag.String("email", "", "Superuser email address")
	fullNameFlag := flag.String("full-name", "", "Superuser display name")
	passwordFlag := flag.String("password", "", "Superuser password (omit for interactive hidden prompt)")
	roleFlag := flag.String("role", "ADMIN", "RBAC role (ADMIN, CODING_LEAD, CDI_SPECIALIST, AUDITOR, PROVIDER)")
	flag.Parse()

	cfg := config.Load()
	db, err := gormpersistence.OpenDatabase(cfg.DBDriver, cfg.DBDSN)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to connect database (%s): %v\n", cfg.DBDriver, err)
		os.Exit(1)
	}
	userRepo := gormpersistence.NewGormUserRepository(db)
	reader := bufio.NewReader(os.Stdin)

	username := strings.TrimSpace(*usernameFlag)
	for username == "" {
		username = promptLine(reader, "Username: ")
		if username == "" {
			fmt.Println("Error: Username cannot be blank.")
		}
	}

	if _, err := userRepo.GetByUsername(context.Background(), username); err == nil {
		fmt.Fprintf(os.Stderr, "Error: That username (%s) is already taken.\n", username)
		os.Exit(1)
	}

	email := strings.TrimSpace(*emailFlag)
	for email == "" || !strings.Contains(email, "@") {
		email = promptLine(reader, "Email address: ")
		if email == "" || !strings.Contains(email, "@") {
			fmt.Println("Error: Enter a valid email address.")
		}
	}

	if _, err := userRepo.GetByEmail(context.Background(), email); err == nil {
		fmt.Fprintf(os.Stderr, "Error: That email (%s) is already registered.\n", email)
		os.Exit(1)
	}

	fullName := strings.TrimSpace(*fullNameFlag)
	if fullName == "" && *usernameFlag == "" {
		fullName = promptLine(reader, "Full name (optional): ")
	}
	if fullName == "" {
		fullName = username
	}

	password := *passwordFlag
	if password == "" {
		for {
			p1 := promptPassword(reader, "Password: ")
			if len(p1) < 8 {
				fmt.Println("Error: This password is too short. It must contain at least 8 characters.")
				continue
			}
			p2 := promptPassword(reader, "Password (again): ")
			if p1 != p2 {
				fmt.Println("Error: Your passwords didn't match.")
				continue
			}
			password = p1
			break
		}
	} else if len(password) < 8 {
		fmt.Fprintln(os.Stderr, "Error: Password must contain at least 8 characters.")
		os.Exit(1)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to hash password: %v\n", err)
		os.Exit(1)
	}

	role := strings.ToUpper(strings.TrimSpace(*roleFlag))
	if role == "" {
		role = "ADMIN"
	}

	now := time.Now().UTC()
	user := &domain.User{
		ID:           newID("usr"),
		Username:     username,
		Email:        strings.ToLower(email),
		FullName:     fullName,
		Role:         role,
		PasswordHash: string(hash),
		IsSuperuser:  true,
		Active:       true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := userRepo.Create(context.Background(), user); err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to create superuser: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Superuser created successfully (%s | role=%s | id=%s).\n", user.Username, user.Role, user.ID)
}

func promptLine(r *bufio.Reader, label string) string {
	fmt.Print(label)
	line, _ := r.ReadString('\n')
	return strings.TrimSpace(line)
}

func promptPassword(r *bufio.Reader, label string) string {
	fmt.Print(label)
	// Hide terminal echo when stdin is an interactive TTY
	if fi, err := os.Stdin.Stat(); err == nil && (fi.Mode()&os.ModeCharDevice) != 0 {
		_ = exec.Command("stty", "-F", "/dev/tty", "-echo").Run()
		defer func() {
			_ = exec.Command("stty", "-F", "/dev/tty", "echo").Run()
			fmt.Println()
		}()
	}
	line, _ := r.ReadString('\n')
	return strings.TrimRight(line, "\r\n")
}

func newID(prefix string) string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return prefix + "_" + hex.EncodeToString(b[:])
}
