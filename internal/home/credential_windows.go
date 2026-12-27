package home

import (
	"macrodeck/internal/config"
	"macrodeck/internal/secret"
	"os"
)

func (c *Client) saveToken(token string) error {
	if token == "" {
		err := os.Remove(c.file)
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	data, err := secret.Protect([]byte(token), c.base, true)
	if err != nil {
		return err
	}
	return config.Replace(c.file, data)
}
func (c *Client) loadToken() string {
	data, err := os.ReadFile(c.file)
	if err != nil {
		return ""
	}
	raw, err := secret.Protect(data, c.base, false)
	if err != nil {
		return ""
	}
	defer clear(raw)
	return string(raw)
}
