package postgresql

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/voznikaetnepriyazn/Good-service/internal/models/good"
	"github.com/voznikaetnepriyazn/Good-service/internal/storage"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5"
	"github.com/lib/pq"
)

type Storage struct {
	db *sql.DB
}

func New(storagePath string) (*Storage, error) {
	const op = "storage.postgresql.New"

	db, err := sql.Open("pgx", storagePath)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("%s: failed to ping db: %w", op, err)
	}

	return &Storage{db: db}, nil
}

func (s *Storage) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

func (s *Storage) AddURL(g good.Good) (good.Good, error) {
	const op = "storage.postgresql.addURL"

	if g.Id == uuid.Nil {
		g.Id = uuid.New()
	}

	stmt, err := s.db.Prepare(`
		INSERT INTO goods (id, name, price, brand, type, stock, images) 
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`)
	if err != nil {
		return good.Good{}, fmt.Errorf("%s: prepare statement: %w", op, err)
	}
	defer stmt.Close()

	// use pq.Array for correct slice sending in TEXT[]
	_, err = stmt.Exec(
		g.Id,
		g.Name,
		g.Price,
		g.Brand,
		g.Type,
		g.Stock,
		pq.Array(g.Images), // instead StringArray
	)
	if err != nil {
		return good.Good{}, fmt.Errorf("%s: execute query: %w", op, err)
	}

	return g, nil
}

func (s *Storage) DeleteURL(id uuid.UUID) error {
	const op = "storage.postgresql.deleteURL"

	stmt, err := s.db.Prepare(
		`DELETE FROM goods WHERE id = $1`)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer stmt.Close()

	_, err = stmt.Exec(id)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Storage) GetAllURL() ([]good.Good, error) {
	const op = "storage.postgresql.getAllURL"

	stmt, err := s.db.Prepare(`
		SELECT id, name, price, brand, type, stock, images
		FROM goods 
		ORDER BY name ASC
		`)
	if err != nil {
		return []good.Good{}, fmt.Errorf("%s: %w", op, err)
	}
	defer stmt.Close()

	rows, err := stmt.Query()
	if err != nil {
		return []good.Good{}, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var goods []good.Good

	for rows.Next() {
		var g good.Good

		g.Images = make([]string, 0)

		err := rows.Scan(
			&g.Id,
			&g.Name,
			&g.Price,
			&g.Brand,
			&g.Type,
			&g.Stock,
			pq.Array(&g.Images),
		)
		if err != nil {
			return nil, fmt.Errorf("%s: scan failed: %w", op, err)
		}

		for i := range g.Images { // in getbyid too
			g.Images[i] = strings.ReplaceAll(g.Images[i], "{", "")
			g.Images[i] = strings.ReplaceAll(g.Images[i], "}", "")
			g.Images[i] = strings.ReplaceAll(g.Images[i], "\"", "")
		}

		goods = append(goods, g)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: rows loop error: %w", op, err)
	}
	return goods, nil
}

func (s *Storage) GetByIdURL(id uuid.UUID) (good.Good, error) {
	const op = "storage.postgresql.getByIdURL"

	stmt, err := s.db.Prepare(`
		SELECT id, name, price, brand, type, stock, images 
		FROM goods 
		WHERE id = $1
	`)
	if err != nil {
		return good.Good{}, fmt.Errorf("%s: prepare: %w", op, err)
	}
	defer stmt.Close()

	var g good.Good

	g.Images = make([]string, 0)

	err = stmt.QueryRow(id).Scan(
		&g.Id,
		&g.Name,
		&g.Price,
		&g.Brand,
		&g.Type,
		&g.Stock,
		pq.Array(&g.Images),
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return good.Good{}, storage.ErrUrlNotFound
		}
		return good.Good{}, fmt.Errorf("%s: scan: %w", op, err)
	}

	for i := range g.Images {
		g.Images[i] = strings.ReplaceAll(g.Images[i], "{", "")
		g.Images[i] = strings.ReplaceAll(g.Images[i], "}", "")
		g.Images[i] = strings.ReplaceAll(g.Images[i], "\"", "")
	}

	return g, nil
}

func (s *Storage) UpdateURL(g good.Good) error {
	const op = "storage.postgresql.updateURL"

	stmt, err := s.db.Prepare(`
		UPDATE goods
		SET name = $1, price = $2, brand = $3, type = $4, stock = $5, images = $6
		WHERE id = $7
	`)
	if err != nil {
		return fmt.Errorf("%s: prepare statement: %w", op, err)
	}
	defer stmt.Close()

	res, err := stmt.Exec(
		g.Name,
		g.Price,
		g.Brand,
		g.Type,
		g.Stock,
		pq.Array(g.Images),
		g.Id,
	)
	if err != nil {
		return fmt.Errorf("%s: execute update: %w", op, err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: rows affected: %w", op, err)
	}

	if rowsAffected == 0 {
		return storage.ErrUrlNotFound
	}

	return nil
}

func (s *Storage) GetListOfGoodsByBrand(brandName string) ([]good.Good, error) {
	const op = "storage.postgresql.getlistofgoodsbybrand"

	stmt, err := s.db.Prepare(`
		SELECT id, name, price, brand, type, stock, images
		FROM goods 
		WHERE brand = $1
		ORDER BY name ASC
		`)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer stmt.Close()

	rows, err := stmt.Query(brandName)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var goods []good.Good
	for rows.Next() {
		var g good.Good

		g.Images = make([]string, 0)

		err := rows.Scan(
			&g.Id,
			&g.Name,
			&g.Price,
			&g.Brand,
			&g.Type,
			&g.Stock,
			pq.Array(&g.Images),
		)
		if err != nil {
			return nil, fmt.Errorf("%s: scan failed: %w", op, err)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: rows loop error: %w", op, err)
	}

	return goods, nil
}

func (s *Storage) GetListOfGoodsByType(goodsType string) ([]good.Good, error) {
	const op = "storage.postgresql.getlistofgoodsbytype"

	stmt, err := s.db.Prepare(`
		SELECT id, name, price, brand, type, stock, images
		FROM goods 
		WHERE type = $1
		ORDER BY name ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer stmt.Close()

	rows, err := stmt.Query(goodsType)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var goods []good.Good

	for rows.Next() {
		var g good.Good

		g.Images = make([]string, 0)

		err := rows.Scan(
			&g.Id,
			&g.Name,
			&g.Price,
			&g.Brand,
			&g.Type,
			&g.Stock,
			pq.Array(&g.Images),
		)
		if err != nil {
			return nil, fmt.Errorf("%s: scan failed: %w", op, err)
		}
		goods = append(goods, g)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: rows loop error: %w", op, err)
	}

	return goods, nil
}

func (s *Storage) IsAvaliableForOrder(id uuid.UUID) (bool, error) {
	const op = "storage.postgresql.isavaliablefororder"

	resGood, err := s.GetByIdURL(id)
	if err != nil {
		return false, fmt.Errorf("%s, %w", op, err)
	}

	if resGood.Stock <= 0 {
		return false, nil
	}
	return true, nil
}

func (s *Storage) RestOfGood(id uuid.UUID) (int, error) {
	const op = "storage.postgresql.restofgood"

	resGood, err := s.GetByIdURL(id)
	if err != nil {
		return 0, fmt.Errorf("%s, %w", op, err)
	}

	return resGood.Stock, nil
}
