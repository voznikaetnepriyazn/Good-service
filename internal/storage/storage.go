package storage

import (
	"errors"

	"github.com/voznikaetnepriyazn/Good-service/internal/models/good"

	"github.com/google/uuid"
)

var (
	ErrUrlNotFound   = errors.New("url not found")
	ErrUrlExist      = errors.New("url exist")
	ErrGoodsNotFound = errors.New("goods not found")
)

type GoodService interface {
	AddURL(g good.Good) (good.Good, error)

	DeleteURL(id uuid.UUID) error

	GetAllURL() ([]good.Good, error)

	GetByIdURL(id uuid.UUID) (good.Good, error)

	UpdateURL(g good.Good) error

	GetListOfGoodsByBrand(brandName string) ([]good.Good, error)

	GetListOfGoodsByType(goodsType string) ([]good.Good, error)

	IsAvaliableForOrder(id uuid.UUID) (bool, error)

	RestOfGood(id uuid.UUID) (int, error)
}
