package main

import (
	"context"
	"net/http"
	"strconv"
	"time"
)

// GET /feedback
func (app *application) listFeedback(w http.ResponseWriter, r *http.Request) {
	query := `SELECT id, created_at, updated_at, name, email, subject, message FROM feedback ORDER BY id`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var feedbacks []Feedback
	for rows.Next() {
		var f Feedback
		err := rows.Scan(&f.ID, &f.CreatedAt, &f.UpdatedAt, &f.Name, &f.Email, &f.Subject, &f.Message)
		if err != nil {
			app.serverError(w, err)
			return
		}
		feedbacks = append(feedbacks, f)
	}
	if err = rows.Err(); err != nil {
		app.serverError(w, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"feedback": feedbacks}, nil)
	if err != nil {
		app.serverError(w, err)
	}
}

// POST /feedback
func (app *application) createFeedback(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name    string `json:"name"`
		Email   string `json:"email"`
		Subject string `json:"subject"`
		Message string `json:"message"`
	}

	err := app.readJSON(w, r, &input)
	if err != nil {
		app.badRequest(w, err.Error())
		return
	}

	query := `
		INSERT INTO feedback (name, email, subject, message)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at`

	var f Feedback
	f.Name = input.Name
	f.Email = input.Email
	f.Subject = input.Subject
	f.Message = input.Message

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	err = app.db.QueryRowContext(ctx, query,
		input.Name, input.Email, input.Subject, input.Message,
	).Scan(&f.ID, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		app.serverError(w, err)
		return
	}

	err = app.writeJSON(w, http.StatusCreated, envelope{"feedback": f}, nil)
	if err != nil {
		app.serverError(w, err)
	}
}

// GET /feedback/{id}
func (app *application) getFeedback(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		app.notFound(w)
		return
	}

	query := `
		SELECT id, created_at, updated_at, name, email, subject, message
		FROM feedback
		WHERE id = $1`

	var f Feedback

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	err = app.db.QueryRowContext(ctx, query, id).Scan(
		&f.ID, &f.CreatedAt, &f.UpdatedAt, &f.Name, &f.Email, &f.Subject, &f.Message,
	)
	if err != nil {
		app.notFound(w)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"feedback": f}, nil)
	if err != nil {
		app.serverError(w, err)
	}
}

// PUT /feedback/{id}
func (app *application) updateFeedback(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		app.notFound(w)
		return
	}

	var input struct {
		Name    string `json:"name"`
		Email   string `json:"email"`
		Subject string `json:"subject"`
		Message string `json:"message"`
	}

	err = app.readJSON(w, r, &input)
	if err != nil {
		app.badRequest(w, err.Error())
		return
	}

	query := `
		UPDATE feedback
		SET name = $1, email = $2, subject = $3, message = $4, updated_at = NOW()
		WHERE id = $5`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	result, err := app.db.ExecContext(ctx, query,
		input.Name, input.Email, input.Subject, input.Message, id,
	)
	if err != nil {
		app.serverError(w, err)
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		app.serverError(w, err)
		return
	}
	if rowsAffected == 0 {
		app.notFound(w)
		return
	}

	updated := Feedback{ID: id, Name: input.Name, Email: input.Email, Subject: input.Subject, Message: input.Message}
	err = app.writeJSON(w, http.StatusOK, envelope{"feedback": updated}, nil)
	if err != nil {
		app.serverError(w, err)
	}
}

// DELETE /feedback/{id}
func (app *application) deleteFeedback(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		app.notFound(w)
		return
	}

	query := `DELETE FROM feedback WHERE id = $1`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	result, err := app.db.ExecContext(ctx, query, id)
	if err != nil {
		app.serverError(w, err)
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		app.serverError(w, err)
		return
	}
	if rowsAffected == 0 {
		app.notFound(w)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GET /feedback/names
func (app *application) listNames(w http.ResponseWriter, r *http.Request) {
	query := `SELECT name FROM feedback ORDER BY id`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		err := rows.Scan(&name)
		if err != nil {
			app.serverError(w, err)
			return
		}
		names = append(names, name)
	}
	if err = rows.Err(); err != nil {
		app.serverError(w, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"names": names}, nil)
	if err != nil {
		app.serverError(w, err)
	}
}

// GET /feedback/emails
func (app *application) listEmails(w http.ResponseWriter, r *http.Request) {
	query := `SELECT email FROM feedback ORDER BY id`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var emails []string
	for rows.Next() {
		var email string
		err := rows.Scan(&email)
		if err != nil {
			app.serverError(w, err)
			return
		}
		emails = append(emails, email)
	}
	if err = rows.Err(); err != nil {
		app.serverError(w, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"emails": emails}, nil)
	if err != nil {
		app.serverError(w, err)
	}
}

// GET /feedback/subjects
func (app *application) listSubjects(w http.ResponseWriter, r *http.Request) {
	query := `SELECT subject FROM feedback ORDER BY id`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var subjects []string
	for rows.Next() {
		var subject string
		err := rows.Scan(&subject)
		if err != nil {
			app.serverError(w, err)
			return
		}
		subjects = append(subjects, subject)
	}
	if err = rows.Err(); err != nil {
		app.serverError(w, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"subjects": subjects}, nil)
	if err != nil {
		app.serverError(w, err)
	}
}

// GET /feedback/messages
func (app *application) listMessages(w http.ResponseWriter, r *http.Request) {
	query := `SELECT message FROM feedback ORDER BY id`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var messages []string
	for rows.Next() {
		var message string
		err := rows.Scan(&message)
		if err != nil {
			app.serverError(w, err)
			return
		}
		messages = append(messages, message)
	}
	if err = rows.Err(); err != nil {
		app.serverError(w, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"messages": messages}, nil)
	if err != nil {
		app.serverError(w, err)
	}
}

// GET /health
func (app *application) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	err := app.db.PingContext(ctx)
	dbStatus := "reachable"
	if err != nil {
		dbStatus = "unreachable: " + err.Error()
	}

	extra := http.Header{"Cache-Control": []string{"public, max-age=30"}}
	err = app.writeJSON(w, http.StatusOK, envelope{
		"status":    "available",
		"database":  dbStatus,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	}, extra)
	if err != nil {
		app.serverError(w, err)
	}
}
