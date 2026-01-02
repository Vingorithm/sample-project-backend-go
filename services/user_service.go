package services

import "go-sample/repositories"

func GetAllUsers() []string {
	return repositories.FetchUsers()
}
