package service

import (
	"api/models"
	"api/repository"
	"errors"
	"strings"
)

func FetchAllTasks() []models.Task {
	return repository.GetAllTasks()
}

func AddNewTask(input models.Task) (models.Task, error) {
	// Contoh aturan bisnis: judul nggak boleh cuma spasi kosong
	if strings.TrimSpace(input.Title) == "" {
		return models.Task{}, errors.New("judul task tidak boleh kosong atau hanya spasi")
	}

	created := repository.CreateTask(input)
	return created, nil
}
