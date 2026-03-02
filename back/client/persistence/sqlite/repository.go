package sqlite

import (
	"database/sql"
	"time"

	"github.com/francisco/proyecto-clean-architecture/domain/message"
	_ "modernc.org/sqlite"
)

var _ message.MessageRepository = (*SQLiteRepository)(nil)

type SQLiteRepository struct {
	db *sql.DB
}

func NewSQLiteRepository(dbPath string) (*SQLiteRepository, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS messages (
		id TEXT PRIMARY KEY,
		author TEXT,
		text TEXT,
		timestamp DATETIME
	)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &SQLiteRepository{db: db}, nil
}

func (r *SQLiteRepository) Save(msg message.Message) error {
	_, err := r.db.Exec(
		"INSERT INTO messages (id, author, text, timestamp) VALUES (?, ?, ?, ?)",
		msg.ID, msg.Author, msg.Text, msg.Timestamp,
	)
	return err
}

func (r *SQLiteRepository) GetAll() ([]message.Message, error) {
	rows, err := r.db.Query("SELECT id, author, text, timestamp FROM messages ORDER BY timestamp ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var msgs []message.Message
	for rows.Next() {
		var m message.Message
		var ts string
		if err := rows.Scan(&m.ID, &m.Author, &m.Text, &ts); err != nil {
			return nil, err
		}
		m.Timestamp, _ = time.Parse(time.RFC3339Nano, ts)
		msgs = append(msgs, m)
	}
	return msgs, rows.Err()
}

func (r *SQLiteRepository) Delete(id string) error {
	res, err := r.db.Exec("DELETE FROM messages WHERE id = ?", id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return message.ErrMessageNotFound
	}
	return nil
}

func (r *SQLiteRepository) Close() error {
	return r.db.Close()
}
