package gitugo

import (
	"fmt"
	"os"
)

func GetEnv(key string) (env string) {
	env, found := os.LookupEnv(key)
	if !found || env == "" {
		fmt.Printf("env %s is not set\n", key)
		os.Exit(1)
	}
	return env
}
