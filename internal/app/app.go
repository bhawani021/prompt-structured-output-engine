package app

import (
	"fmt"
	"runtime"
)

func Name() string {
	return "Prompt and Structed output Engineering platform"
}

func Version() string {
	return "1.0.0"
}

func Run() {
	fmt.Println(Name())
	fmt.Println("Version: ", Version())
	fmt.Println("Go Version: ", runtime.Version())
	fmt.Println("Operating System: ", runtime.GOOS)
	fmt.Println("Status: Initialized")
}
