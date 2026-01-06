package auth

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Credentials struct {
	Token string `json:"token"`
}

func GetAuthFilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".raindrop-auth.json"), nil
}

func SaveToken(token string) error {
	authFile, err := GetAuthFilePath()
	if err != nil {
		return err
	}

	creds := Credentials{Token: token}
	data, err := json.MarshalIndent(creds, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(authFile, data, 0600)
}

func GetAuthHeader() (string, error) {
	authFile, err := GetAuthFilePath()
	if err != nil {
		return "", err
	}

	data, err := os.ReadFile(authFile)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("not authenticated. Run 'raindrop auth login --token <token>' first")
		}
		return "", err
	}

	var creds Credentials
	if err := json.Unmarshal(data, &creds); err != nil {
		return "", err
	}

	if creds.Token == "" {
		return "", fmt.Errorf("token not found in auth file")
	}

	return "Bearer " + creds.Token, nil
}

func RemoveAuth() error {
	authFile, err := GetAuthFilePath()
	if err != nil {
		return err
	}

	if err := os.Remove(authFile); err != nil && !os.IsNotExist(err) {
		return err
	}

	return nil
}
