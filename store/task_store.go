package store

import "stability-test-task-api/models"

var Tasks = []models.Task{
	{ID: 1, Title: "Learn Go", Done: false},
	{ID: 2, Title: "Build API", Done: false},
}

func GetAllTasks() []models.Task {
	return Tasks
}

func GetTaskByID(id int) *models.Task {
	// for _, t := range Tasks {
	// 	if t.ID == id {
	// 		return &t
	// 	}
	// }
	// t is a copy of the task in the slice, so returning &t will return a pointer to the copy, not the original task in the slice. This means that any changes made to the returned task will not affect the original task in the slice.
	for i := range Tasks {
		if Tasks[i].ID == id {
			return &Tasks[i]
		}
	}
	return nil
}

func AddTask(task models.Task) {
	Tasks = append(Tasks, task)
}

func DeleteTask(id int) {
	for i, t := range Tasks {
		if t.ID == id {
			Tasks = append(Tasks[:i], Tasks[i+1:]...)
			// adding return statement to exit the function after deleting the task and avoid unnecessary iterations
			return true
		}
	}
	// returning false if task with the given ID was not found
	return false
}
