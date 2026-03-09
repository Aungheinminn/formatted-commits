package config

import (
	"fmt"

	"github.com/99designs/keyring"
)

func SetKeyring(value string) {
	ring, _ := keyring.Open(keyring.Config{
		ServiceName: "formatted-commits",
	})

	err := ring.Set(keyring.Item{
		Key:  "openrouter-api-key",
		Data: []byte(value)})
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println("key, value are successfully set")
}

func GetKeyring() string {
	ring, _ := keyring.Open(keyring.Config{
		ServiceName: "formatted-commits",
	})

	value, err := ring.Get("openrouter-api-key")
	if err != nil {
		fmt.Println(err)
		return ""
	}

	return string(value.Data)
}

func RemoveKeyring() {
	ring, _ := keyring.Open(keyring.Config{
		ServiceName: "formatted-commits",
	})

	err := ring.Remove("openrouter-api-key")
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println("key, value are successfully removed")
}
