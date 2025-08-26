package functions

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func ConnectDB() error {
	var err error
	DSN := fmt.Sprintf("")
	DB, err = sql.Open("mysql", DSN)
	if err != nil {
		return fmt.Errorf("не удалось подключиться к базе данных: %w", err)
	}
	return DB.Ping()
}

func GetColumnByID(ctx context.Context, table, column string, id int) ([]any, error) {
	if DB == nil {
		if err := ConnectDB(); err != nil {
			return nil, fmt.Errorf("failed to connect to database: %w", err)
		}
	}
	query := fmt.Sprintf("SELECT %s FROM %s WHERE id = ?", column, table)
	rows, err := DB.QueryContext(ctx, query, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []any
	for rows.Next() {
		var value any
		if err := rows.Scan(&value); err != nil {
			return nil, err
		}
		results = append(results, value)
	}
	return results, nil
}

func UserExists(ctx context.Context, id int) (bool, error) {
	if DB == nil {
		if err := ConnectDB(); err != nil {
			return false, fmt.Errorf("failed to connect to database: %w", err)
		}
	}
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM users WHERE id = ?)"
	err := DB.QueryRowContext(ctx, query, id).Scan(&exists)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	return exists, nil
}

func CreateUser(ctx context.Context, id int) (sql.Result, error) {
	if DB == nil {
		if err := ConnectDB(); err != nil {
			return nil, fmt.Errorf("failed to connect to database: %w", err)
		}
	}
	query := "INSERT INTO users (id) VALUES (?)"
	return DB.ExecContext(ctx, query, id)
}

func UpdateColumnByID(ctx context.Context, column string, value any, id int) (sql.Result, error) {
	if DB == nil {
		if err := ConnectDB(); err != nil {
			return nil, fmt.Errorf("failed to connect to database: %w", err)
		}
	}

	query := fmt.Sprintf("UPDATE users SET %s = ? WHERE id = ?", column)
	result, err := DB.ExecContext(ctx, query, value, id)
	if err != nil {
		return nil, fmt.Errorf("failed to update %s: %w", column, err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if rows == 0 {
		return nil, fmt.Errorf("no rows were updated")
	}

	return result, nil
}

func IncrementSugarByID(ctx context.Context, id int) (sql.Result, error) {
	if DB == nil {
		if err := ConnectDB(); err != nil {
			return nil, fmt.Errorf("failed to connect to database: %w", err)
		}
	}
	query := "UPDATE users SET sugar = sugar + 1 WHERE id = ?"
	return DB.ExecContext(ctx, query, id)
}

func AddSugar(ctx context.Context, id int, amount int) (sql.Result, error) {
	if DB == nil {
		if err := ConnectDB(); err != nil {
			return nil, fmt.Errorf("failed to connect to database: %w", err)
		}
	}
	query := "UPDATE users SET sugar = sugar + ? WHERE id = ?"
	return DB.ExecContext(ctx, query, amount, id)
}

func AddStolichnaya(ctx context.Context, id int, amount int) (sql.Result, error) {
	if DB == nil {
		if err := ConnectDB(); err != nil {
			return nil, fmt.Errorf("failed to connect to database: %w", err)
		}
	}
	query := "UPDATE users SET stolichnaya = stolichnaya + ? WHERE id = ?"
	return DB.ExecContext(ctx, query, amount, id)
}

func RemStolichnaya(ctx context.Context, id int, amount int) (sql.Result, error) {
	if DB == nil {
		if err := ConnectDB(); err != nil {
			return nil, fmt.Errorf("failed to connect to database: %w", err)
		}
	}
	query := "UPDATE users SET stolichnaya = stolichnaya - ? WHERE id = ?"
	return DB.ExecContext(ctx, query, amount, id)
}

func RemSugar(ctx context.Context, id int, amount int) (sql.Result, error) {
	if DB == nil {
		if err := ConnectDB(); err != nil {
			return nil, fmt.Errorf("failed to connect to database: %w", err)
		}
	}
	query := "UPDATE users SET sugar = sugar - ? WHERE id = ?"
	return DB.ExecContext(ctx, query, amount, id)
}

func GetTopUsersBySugar(ctx context.Context, limit int) ([]struct {
	ID    int
	Name  string
	Sugar int
	Link  string
}, error) {
	if DB == nil {
		if err := ConnectDB(); err != nil {
			return nil, fmt.Errorf("failed to connect to database: %w", err)
		}
	}

	query := "SELECT id, COALESCE(name, '') AS name, sugar FROM users ORDER BY sugar DESC LIMIT ?"
	rows, err := DB.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []struct {
		ID    int
		Name  string
		Sugar int
		Link  string
	}

	for rows.Next() {
		var user struct {
			ID    int
			Name  string
			Sugar int
			Link  string
		}
		if err := rows.Scan(&user.ID, &user.Name, &user.Sugar); err != nil {
			return nil, err
		}

		if user.Name == "" {
			user.Name = fmt.Sprintf("ID %d", user.ID)
		}

		user.Link = fmt.Sprintf("<a href='tg://openmessage?user_id=%d'>%s</a>", user.ID, user.Name)
		users = append(users, user)
	}

	return users, nil
}
