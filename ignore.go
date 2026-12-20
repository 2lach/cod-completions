package main

import (
	"fmt"

	"github.com/dim-an/cod/server"
)

func userConfigPath() string {
	configuration, err := server.DefaultConfiguration()
	verifyFatal(err)
	return configuration.GetUserConfiguration()
}

func ignoreAddMain(executable string) {
	path := userConfigPath()
	added, err := server.AddIgnoreRule(path, executable)
	verifyFatal(err)
	if added {
		fmt.Printf("cod: added ignore rule for %s to %s\n", executable, path)
	} else {
		fmt.Printf("cod: ignore rule for %s already exists\n", executable)
	}
}

func ignoreListMain() {
	rules, err := server.ListIgnoreRules(userConfigPath())
	verifyFatal(err)
	for _, r := range rules {
		fmt.Println(r)
	}
}

func ignoreRemoveMain(executable string) {
	path := userConfigPath()
	verifyFatal(server.RemoveIgnoreRule(path, executable))
	fmt.Printf("cod: removed ignore rule for %s from %s\n", executable, path)
}
