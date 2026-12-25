package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"kam/internal/core/accounts"
	"kam/internal/platform/product"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/term"
)

// resetAccount gives someone who is locked out a new password and takes away their two-step sign-in. Without
// --password it asks for the password, hidden, at the terminal, or reads one line when its input is not a terminal.
// When the account may not have a password, it says so and asks first; --yes agrees. When password sign-in is off
// for this kam, it says so at the end, since the new password works only once that is on.
func resetAccount(ctx context.Context, db *pgxpool.Pool, email string, flags []string) error {
	password, given, yes := "", false, false
	for i := 0; i < len(flags); i++ {
		switch {
		case flags[i] == "--password" && i+1 < len(flags):
			password, given = flags[i+1], true
			i++
		case strings.HasPrefix(flags[i], "--password="):
			password, given = strings.TrimPrefix(flags[i], "--password="), true
		case flags[i] == "--yes":
			yes = true
		default:
			return errors.New("usage: kam account reset EMAIL [--password PASSWORD] [--yes]")
		}
	}
	check, err := accounts.CheckReset(ctx, db, email)
	if err != nil {
		return err
	}
	if err := agreeToReset(check, yes); err != nil {
		return err
	}
	if !given {
		if password, err = askPassword(); err != nil {
			return err
		}
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := accounts.ResetAccount(ctx, tx, email, password); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	fmt.Println("The account has the new password and may sign in with it, its two-step sign-in was reset, and its sessions ended.")
	if check.PasswordsOff {
		fmt.Fprintln(os.Stderr, "Warning: password sign-in is off for this "+product.Name+", so the new password works only once it is on. Run: kam enable password-login")
	}
	return nil
}

// enablePasswordLogin turns password sign-in on for everyone.
func enablePasswordLogin(ctx context.Context, db *pgxpool.Pool) error {
	changed, err := accounts.EnablePasswordLogin(ctx, db)
	if err != nil {
		return err
	}
	if changed {
		fmt.Println("Password sign-in is on for everyone who may have a password.")
	} else {
		fmt.Println("Password sign-in was on already. Nothing changed.")
	}
	return nil
}

// agreeToReset asks before an account that may not have a password is given one.
func agreeToReset(check accounts.ResetCheck, yes bool) error {
	if !check.AccountOff || yes {
		return nil
	}
	fmt.Fprintln(os.Stderr, "This account may not have a password, so it signs in only through a provider. The reset allows one.")
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return errors.New("nothing changed: run again with --yes to reset all the same")
	}
	fmt.Fprint(os.Stderr, "Reset all the same? [y/N] ")
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	if answer := strings.ToLower(strings.TrimSpace(line)); answer != "y" && answer != "yes" {
		return errors.New("nothing changed")
	}
	return nil
}

func askPassword() (string, error) {
	in := int(os.Stdin.Fd())
	if !term.IsTerminal(in) {
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && line == "" {
			return "", errors.New("give the new password with --password, or on the input")
		}
		return strings.TrimRight(line, "\r\n"), nil
	}
	read := func(prompt string) (string, error) {
		fmt.Fprint(os.Stderr, prompt)
		value, err := term.ReadPassword(in)
		fmt.Fprintln(os.Stderr)
		return string(value), err
	}
	first, err := read("New password: ")
	if err != nil {
		return "", err
	}
	again, err := read("The same again: ")
	if err != nil {
		return "", err
	}
	if first != again {
		return "", errors.New("the two passwords differ")
	}
	return first, nil
}
