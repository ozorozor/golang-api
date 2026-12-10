package repository

import "api/models"

// Simulasi database di memory
var tasks = []models.Task{
	{ID: 1, Title: "Belajar Struktur Folder Go", Done: true},
}
var nextID = 2

func GetAllTasks() []models.Task {
	return tasks
}

func CreateTask(task models.Task) models.Task {
	task.ID = nextID
	nextID++
	tasks = append(tasks, task)
	return task
}
