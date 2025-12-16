package main

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Database struct {
	db *sql.DB
}

type Word struct {
	ID   int
	Word string
}

type IncorrectWord struct {
	ID        int
	Word      string
	Attempts  int
	LastAsked time.Time
}

func NewDatabase(dbPath string) (*Database, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	database := &Database{db: db}
	if err := database.initSchema(); err != nil {
		return nil, err
	}

	return database, nil
}

func (d *Database) initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS words (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		word TEXT NOT NULL UNIQUE
	);

	CREATE TABLE IF NOT EXISTS incorrect_words (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		word TEXT NOT NULL UNIQUE,
		attempts INTEGER DEFAULT 1,
		last_asked DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS answered_words (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		word TEXT NOT NULL UNIQUE,
		answered_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS user_progress (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		current_word_index INTEGER DEFAULT 0,
		total_correct INTEGER DEFAULT 0,
		total_incorrect INTEGER DEFAULT 0
	);
	`

	_, err := d.db.Exec(schema)
	return err
}

func (d *Database) InsertWords(words []string) error {
	tx, err := d.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare("INSERT OR IGNORE INTO words (word) VALUES (?)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, word := range words {
		_, err := stmt.Exec(word)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (d *Database) GetWordCount() (int, error) {
	var count int
	err := d.db.QueryRow("SELECT COUNT(*) FROM words").Scan(&count)
	return count, err
}

func (d *Database) GetWordByIndex(index int) (string, error) {
	var word string
	err := d.db.QueryRow("SELECT word FROM words LIMIT 1 OFFSET ?", index).Scan(&word)
	return word, err
}

func (d *Database) AddIncorrectWord(word string) error {
	_, err := d.db.Exec(`
		INSERT INTO incorrect_words (word, attempts, last_asked)
		VALUES (?, 1, CURRENT_TIMESTAMP)
		ON CONFLICT(word) DO UPDATE SET
			attempts = attempts + 1,
			last_asked = CURRENT_TIMESTAMP
	`, word)
	return err
}

func (d *Database) GetIncorrectWords() ([]IncorrectWord, error) {
	rows, err := d.db.Query(`
		SELECT id, word, attempts, last_asked
		FROM incorrect_words
		ORDER BY last_asked ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var words []IncorrectWord
	for rows.Next() {
		var w IncorrectWord
		if err := rows.Scan(&w.ID, &w.Word, &w.Attempts, &w.LastAsked); err != nil {
			return nil, err
		}
		words = append(words, w)
	}
	return words, nil
}

func (d *Database) RemoveIncorrectWord(word string) error {
	_, err := d.db.Exec("DELETE FROM incorrect_words WHERE word = ?", word)
	return err
}

func (d *Database) UpdateProgress(currentIndex, totalCorrect, totalIncorrect int) error {
	_, err := d.db.Exec(`
		INSERT OR REPLACE INTO user_progress (id, current_word_index, total_correct, total_incorrect)
		VALUES (1, ?, ?, ?)
	`, currentIndex, totalCorrect, totalIncorrect)
	return err
}

func (d *Database) GetProgress() (currentIndex, totalCorrect, totalIncorrect int, err error) {
	err = d.db.QueryRow(`
		SELECT current_word_index, total_correct, total_incorrect
		FROM user_progress WHERE id = 1
	`).Scan(&currentIndex, &totalCorrect, &totalIncorrect)

	if err == sql.ErrNoRows {
		// Initialize if not exists
		d.db.Exec("INSERT INTO user_progress (id, current_word_index, total_correct, total_incorrect) VALUES (1, 0, 0, 0)")
		return 0, 0, 0, nil
	}

	return currentIndex, totalCorrect, totalIncorrect, err
}

func (d *Database) GetRandomUnansweredWord() (string, error) {
	var word string
	err := d.db.QueryRow(`
		SELECT word FROM words
		WHERE word NOT IN (SELECT word FROM answered_words)
		ORDER BY RANDOM()
		LIMIT 1
	`).Scan(&word)
	return word, err
}

func (d *Database) MarkWordAsAnswered(word string) error {
	_, err := d.db.Exec(`
		INSERT OR IGNORE INTO answered_words (word, answered_at)
		VALUES (?, CURRENT_TIMESTAMP)
	`, word)
	return err
}

func (d *Database) GetAnsweredCount() (int, error) {
	var count int
	err := d.db.QueryRow("SELECT COUNT(*) FROM answered_words").Scan(&count)
	return count, err
}

func (d *Database) ResetAnsweredWords() error {
	_, err := d.db.Exec("DELETE FROM answered_words")
	return err
}

func (d *Database) Close() error {
	return d.db.Close()
}
