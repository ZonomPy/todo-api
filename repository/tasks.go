package repository

import (
	"database/sql"
	"strconv"

	"todo-api/models"
)

func GetAllTasks(db *sql.DB, filter models.TaskFilter) ([]models.Task, error) {
	var tasks []models.Task
	rows, err := db.Query(`
	SELECT id,title,description,done,user_id 
	FROM tasks
	ORDER BY id 
	LIMIT $1 OFFSET $2`, filter.Limit, filter.Offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var task models.Task
		err := rows.Scan(
			&task.Id,
			&task.Title,
			&task.Description,
			&task.Done,
			&task.UserId,
		)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	err = rows.Err()
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

func SearchTask(db *sql.DB, filter models.TaskFilter) ([]models.Task, error) {
	var tasks []models.Task
	search := "%" + filter.Search + "%"
	rows, err := db.Query(`SELECT id,title,description,done,user_id 
	FROM tasks
	WHERE title ILIKE $1 OR description ILIKE $1
	ORDER BY id
	LIMIT $2 OFFSET $3`,
		search, filter.Limit, filter.Offset)

	if err != nil {
		return []models.Task{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var task models.Task
		err := rows.Scan(
			&task.Id,
			&task.Title,
			&task.Description,
			&task.Done,
			&task.UserId,
		)
		if err != nil {
			return []models.Task{}, err
		}
		tasks = append(tasks, task)
	}
	err = rows.Err()
	if err != nil {
		return []models.Task{}, err
	}
	return tasks, nil
}

func GetTaskByDone(db *sql.DB, done bool) ([]models.Task, error) {
	var tasks []models.Task

	rows, err := db.Query("SELECT id,title,description,done,user_id FROM tasks WHERE done = $1", done)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var task models.Task
		err = rows.Scan(
			&task.Id,
			&task.Title,
			&task.Description,
			&task.Done,
			&task.UserId,
		)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)

	}
	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return tasks, nil

}

func CreateTask(db *sql.DB, task models.Task) (models.Task, error) {
	row := db.QueryRow("INSERT INTO tasks (title,description,done,user_id) VALUES($1,$2,$3,$4) RETURNING id,title,description,done,user_id",
		task.Title,
		task.Description,
		task.Done,
		task.UserId)

	var createdTask models.Task
	err := row.Scan(
		&createdTask.Id,
		&createdTask.Title,
		&createdTask.Description,
		&createdTask.Done,
		&createdTask.UserId,
	)
	if err != nil {
		return models.Task{}, err
	}
	return createdTask, nil

}

func DeleteTask(db *sql.DB, id int) error {
	_, err := db.Exec("DELETE FROM tasks WHERE id = $1", id)
	return err
}

func UpdateTask(db *sql.DB, task models.Task, id int) (models.Task, error) {
	row := db.QueryRow("UPDATE tasks SET title=$1,description=$2,done = $3,user_id=$4 WHERE id = $5 RETURNING id,title,description,done,user_id",
		task.Title,
		task.Description,
		task.Done,
		task.UserId,
		id)
	var updateTask models.Task
	err := row.Scan(
		&updateTask.Id,
		&updateTask.Title,
		&updateTask.Description,
		&updateTask.Done,
		&updateTask.UserId,
	)
	if err != nil {
		return models.Task{}, err
	}
	return updateTask, nil

}

func GetTaskbyId(db *sql.DB, id int) (models.Task, error) {
	row := db.QueryRow("SELECT id,title,description,done,user_id FROM tasks WHERE id = $1", id)
	var task models.Task
	err := row.Scan(
		&task.Id,
		&task.Title,
		&task.Description,
		&task.Done,
		&task.UserId,
	)
	if err != nil {
		return models.Task{}, err
	}
	return task, nil

}

func GetTasks(db *sql.DB, filter models.TaskFilter) ([]models.Task, error) {
	search := "%" + filter.Search + "%"

	doneBool := false
	if filter.Done != "" {
		parsedDone, err := strconv.ParseBool(filter.Done)
		if err != nil {
			return nil, err
		}
		doneBool = parsedDone
	}

	rows, err := db.Query(`
		SELECT id, title, description, done, user_id
		FROM tasks
		WHERE (title ILIKE $1 OR description ILIKE $1)
		AND ($2 = '' OR done = $3)
		ORDER BY id
		LIMIT $4 OFFSET $5
	`, search, filter.Done, doneBool, filter.Limit, filter.Offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []models.Task

	for rows.Next() {
		var task models.Task
		err = rows.Scan(
			&task.Id,
			&task.Title,
			&task.Description,
			&task.Done,
			&task.UserId,
		)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, task)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}
