package main

import (
	laravel "go.laravel.com"

	"todo-api-laravel-go/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
