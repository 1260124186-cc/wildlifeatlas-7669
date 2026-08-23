package config

import (
	"fmt"
	"net"
)

func (c Config) Validate() error {
	if c.Address == "" {
		return fmt.Errorf("address is required")
	}
	if _, _, err := net.SplitHostPort(c.Address); err != nil {
		return fmt.Errorf("invalid address: %w", err)
	}
	return nil
}
func (c Config) UsesPersistence() bool { return c.DataPath != "" }
func (c Config) Description() string {
	if c.DataPath == "" {
		return "memory"
	}
	return "json:" + c.DataPath
}
