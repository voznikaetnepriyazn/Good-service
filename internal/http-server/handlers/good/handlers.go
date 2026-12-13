package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"

	//"time"

	"github.com/google/uuid"
	"github.com/valyala/fasthttp"
	uuidparam "github.com/voznikaetnepriyazn/Good-service/internal/http-server/middleware/uuid"
	decodejson "github.com/voznikaetnepriyazn/Good-service/internal/lib/decode"
	"github.com/voznikaetnepriyazn/Good-service/internal/lib/logger/sl"
	valid "github.com/voznikaetnepriyazn/Good-service/internal/lib/validate"
	"github.com/voznikaetnepriyazn/Good-service/internal/models/good"
	"github.com/voznikaetnepriyazn/Good-service/internal/storage"
)

// Обертка для запросов от фронтенда, так как структура товара лежит внутри
type RequestFullStruct struct {
	Good good.Good `json:"good" validate:"required"`
}

// Хэндлер добавления нового товара
func NewAdd(log *slog.Logger, ord storage.GoodService) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		const op = "handlers.good.NewAdd"

		log.Info("handling request to add good", slog.String("op", op))

		var req RequestFullStruct

		// Декодируем входящий JSON в структуру
		if !decodejson.DecodeJSON(ctx, &req, log) {
			ctx.SetStatusCode(fasthttp.StatusBadRequest)
			ctx.SetContentType("application/json")
			ctx.SetBodyString(`{"error": "failed to decode json"}`)
			return
		}

		// Валидируем поля
		if !valid.Validate(ctx, &req, log) {
			ctx.SetStatusCode(fasthttp.StatusBadRequest)
			ctx.SetContentType("application/json")
			ctx.SetBodyString(`{"error": "validation failed"}`)
			return
		}

		// Вызываем метод базы данных (теперь g.Id может генерироваться внутри базы, если он Nil)
		createdGood, err := ord.AddURL(req.Good)
		if err != nil {
			log.Error("failed to add good to storage", sl.Err(err))
			ctx.SetStatusCode(fasthttp.StatusInternalServerError)
			ctx.SetContentType("application/json")
			ctx.SetBodyString(`{"error": "internal server error"}`)
			return
		}

		log.Info("good added successfully", slog.String("id", createdGood.Id.String()))

		// Возвращаем ID созданного товара фронтенду
		ctx.SetStatusCode(fasthttp.StatusCreated)
		ctx.SetContentType("application/json")
		resp, _ := json.Marshal(map[string]interface{}{"status": "OK", "id": createdGood.Id})
		ctx.SetBody(resp)
	}
}

// Хэндлер получения товара по его ID
func NewGetById(log *slog.Logger, ord storage.GoodService) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		const op = "handlers.good.NewGetById"

		log.Info("handling request to get good by id", slog.String("op", op))

		// Получаем UUID, который распарсило наше Middleware
		uuidParam, ok := uuidparam.UUIDFromCtx(ctx, "id")
		if !ok {
			log.Error("could not get id from context")
			ctx.SetStatusCode(fasthttp.StatusBadRequest)
			ctx.SetContentType("application/json")
			ctx.SetBodyString(`{"error": "invalid or missing id parameter"}`)
			return
		}

		// Запрашиваем товар из БД (теперь метод возвращает структуру good.Good)
		resGood, err := ord.GetByIdURL(uuidParam)
		if errors.Is(err, storage.ErrUrlNotFound) {
			log.Info("good not found", slog.String("id", uuidParam.String()))
			ctx.SetStatusCode(fasthttp.StatusNotFound)
			ctx.SetContentType("application/json")
			ctx.SetBodyString(`{"error": "good not found"}`)
			return
		}
		if err != nil {
			log.Error("failed to get good", sl.Err(err))
			ctx.SetStatusCode(fasthttp.StatusInternalServerError)
			ctx.SetContentType("application/json")
			ctx.SetBodyString(`{"error": "internal server error"}`)
			return
		}

		// Сериализуем найденный товар и отправляем фронтенду
		body, err := json.Marshal(map[string]good.Good{"good": resGood})
		if err != nil {
			log.Error("failed to marshal response", sl.Err(err))
			ctx.SetStatusCode(fasthttp.StatusInternalServerError)
			return
		}

		ctx.SetStatusCode(fasthttp.StatusOK)
		ctx.SetContentType("application/json")
		ctx.SetBody(body)
	}
}

// Хэндлер получения списка товаров по типу
func NewGetListOfGoodsByType(log *slog.Logger, ord storage.GoodService) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		const op = "handlers.good.NewGetListOfGoodsByType"

		log.Info("handling request to get goods by type", slog.String("op", op))

		// В роутере этот параметр называется :type (например /api/good/type/:type)
		// Если вы передаете строковое название типа, получаем его через UserValue напрямую
		goodsType, ok := ctx.UserValue("type").(string)
		if !ok || goodsType == "" {
			ctx.SetStatusCode(fasthttp.StatusBadRequest)
			ctx.SetContentType("application/json")
			ctx.SetBodyString(`{"error": "missing type parameter"}`)
			return
		}

		// Получаем товары из БД
		goods, err := ord.GetListOfGoodsByType(goodsType)
		if err != nil {
			log.Error("failed to get goods by type", sl.Err(err))
			ctx.SetStatusCode(fasthttp.StatusInternalServerError)
			ctx.SetContentType("application/json")
			ctx.SetBodyString(`{"error": "internal server error"}`)
			return
		}

		for i := range goods {
			if goods[i].Images == nil {
				goods[i].Images = []string{}
			}
		}

		fmt.Printf("DEBUG: Данные товара: %+v\n", goods[0])

		body, err := json.Marshal(map[string][]good.Good{"goods": goods})
		if err != nil {
			log.Error("failed to marshal goods list", sl.Err(err))
			ctx.SetStatusCode(fasthttp.StatusInternalServerError)
			return
		}

		ctx.SetStatusCode(fasthttp.StatusOK)
		ctx.SetContentType("application/json")
		ctx.SetBody(body)
	}
}

// Хэндлер обновления товара
func NewUpdate(log *slog.Logger, ord storage.GoodService) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		const op = "handlers.good.NewUpdate"

		log.Info("handling request to update good", slog.String("op", op))

		uuidParam, ok := uuidparam.UUIDFromCtx(ctx, "id")
		if !ok {
			ctx.SetStatusCode(fasthttp.StatusBadRequest)
			ctx.SetContentType("application/json")
			ctx.SetBodyString(`{"error": "invalid or missing id parameter"}`)
			return
		}

		var req RequestFullStruct
		if !decodejson.DecodeJSON(ctx, &req, log) {
			ctx.SetStatusCode(fasthttp.StatusBadRequest)
			return
		}

		// Подставляем ID из URL в структуру, чтобы гарантировать обновление нужного товара
		req.Good.Id = uuidParam

		err := ord.UpdateURL(req.Good)
		if errors.Is(err, storage.ErrUrlNotFound) {
			ctx.SetStatusCode(fasthttp.StatusNotFound)
			ctx.SetContentType("application/json")
			ctx.SetBodyString(`{"error": "good not found"}`)
			return
		}
		if err != nil {
			log.Error("failed to update good", sl.Err(err))
			ctx.SetStatusCode(fasthttp.StatusInternalServerError)
			ctx.SetContentType("application/json")
			ctx.SetBodyString(`{"error": "internal server error"}`)
			return
		}

		ctx.SetStatusCode(fasthttp.StatusOK)
		ctx.SetContentType("application/json")
		ctx.SetBodyString(`{"status": "OK"}`)
	}
}

func NewGetListOfGoodsByBrand(log *slog.Logger, ord storage.GoodService) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		const op = "handlers.good.NewGetListOfGoodsByBrand"
		log.Info("handling request to get goods by brand", slog.String("op", op))

		brandName, ok := ctx.UserValue("brand").(string)
		if !ok || brandName == "" {
			// Если бренд ищется по ID товара, переданному в пути:
			uuidParam, okUUID := uuidparam.UUIDFromCtx(ctx, "id")
			if !okUUID {
				ctx.SetStatusCode(fasthttp.StatusBadRequest)
				ctx.SetContentType("application/json")
				ctx.SetBodyString(`{"error": "missing brand or id parameter"}`)
				return
			}
			// Логика поиска по ID товара (сначала узнаем бренд товара, потом ищем похожие)
			currentGood, err := ord.GetByIdURL(uuidParam)
			if err != nil {
				ctx.SetStatusCode(fasthttp.StatusNotFound)
				return
			}
			brandName = currentGood.Brand
		}

		goods, err := ord.GetListOfGoodsByBrand(brandName) // Метод должен быть в вашем хранилище
		if err != nil {
			log.Error("failed to get goods by brand", sl.Err(err))
			ctx.SetStatusCode(fasthttp.StatusInternalServerError)
			return
		}

		for i := range goods {
			if goods[i].Images == nil {
				goods[i].Images = []string{}
			}
		}

		fmt.Printf("DEBUG: Данные товара: %+v\n", goods[0])

		body, err := json.Marshal(map[string][]good.Good{"goods": goods})
		if err != nil {
			ctx.SetStatusCode(fasthttp.StatusInternalServerError)
			return
		}

		ctx.SetStatusCode(fasthttp.StatusOK)
		ctx.SetContentType("application/json")
		ctx.SetBody(body)
	}
}

func NewIsAvaliableForOrder(log *slog.Logger, ord storage.GoodService) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		const op = "handlers.good.NewIsAvaliableForOrder"
		log.Info("handling request to check availability", slog.String("op", op))

		uuidParam, ok := uuidparam.UUIDFromCtx(ctx, "id")
		if !ok {
			ctx.SetStatusCode(fasthttp.StatusBadRequest)
			return
		}

		resGood, err := ord.GetByIdURL(uuidParam)
		if errors.Is(err, storage.ErrUrlNotFound) {
			ctx.SetStatusCode(fasthttp.StatusNotFound)
			return
		}
		if err != nil {
			ctx.SetStatusCode(fasthttp.StatusInternalServerError)
			return
		}

		// Товар доступен, если его количество на складе больше нуля
		available := resGood.Stock > 0

		ctx.SetStatusCode(fasthttp.StatusOK)
		ctx.SetContentType("application/json")
		resp, _ := json.Marshal(map[string]bool{"available": available})
		ctx.SetBody(resp)
	}
}

func NewRestOfGood(log *slog.Logger, ord storage.GoodService) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		const op = "handlers.good.NewRestOfGood"
		log.Info("handling request to get stock rest", slog.String("op", op))

		uuidParam, ok := uuidparam.UUIDFromCtx(ctx, "id")
		if !ok {
			ctx.SetStatusCode(fasthttp.StatusBadRequest)
			return
		}

		resGood, err := ord.GetByIdURL(uuidParam)
		if errors.Is(err, storage.ErrUrlNotFound) {
			ctx.SetStatusCode(fasthttp.StatusNotFound)
			ctx.SetContentType("application/json")
			ctx.SetBodyString(`{"error": "good not found"}`)
			return
		}
		if err != nil {
			ctx.SetStatusCode(fasthttp.StatusInternalServerError)
			return
		}

		ctx.SetStatusCode(fasthttp.StatusOK)
		ctx.SetContentType("application/json")
		resp, _ := json.Marshal(map[string]int{"stock": resGood.Stock})
		ctx.SetBody(resp)
	}
}

func NewGetAll(log *slog.Logger, ord storage.GoodService) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		const op = "handlers.good.NewGetAll"
		log.Info("handling request to get all goods", slog.String("op", op))

		// Вызываем метод получения всех товаров из хранилища
		goods, err := ord.GetAllURL()
		if err != nil {
			log.Error("failed to get all goods", sl.Err(err))
			ctx.SetStatusCode(fasthttp.StatusInternalServerError)
			ctx.SetContentType("application/json")
			ctx.SetBodyString(`{"error": "internal error"}`)
			return
		}

		for i := range goods {
			if goods[i].Images == nil {
				goods[i].Images = []string{}
			}

			for j := range goods[i].Images {
				// Убираем { и } из каждой строки
				goods[i].Images[j] = strings.ReplaceAll(goods[i].Images[j], "{", "")
				goods[i].Images[j] = strings.ReplaceAll(goods[i].Images[j], "}", "")
			}
		}

		fmt.Printf("DEBUG: Данные товара: %+v\n", goods[0])

		// Формируем JSON ответ со слайсом товаров
		body, err := json.Marshal(map[string][]good.Good{"goods": goods})
		if err != nil {
			log.Error("failed to marshal response", sl.Err(err))
			ctx.SetStatusCode(fasthttp.StatusInternalServerError)
			return
		}

		ctx.SetStatusCode(fasthttp.StatusOK)
		ctx.SetContentType("application/json")
		ctx.SetBody(body)
	}
}

func UploadHandler(ctx *fasthttp.RequestCtx) {
	file, err := ctx.FormFile("image")
	if err != nil {
		ctx.Error("Error retrieving file", fasthttp.StatusBadRequest)
		return
	}

	ext := filepath.Ext(file.Filename)
	newName := uuid.New().String() + ext

	// Используйте тот же абсолютный путь, что и в main.go
	savePath := "C:/Users/User/source/repos/microservises/Good/cmd/server/uploads/" + newName

	err = fasthttp.SaveMultipartFile(file, savePath)
	if err != nil {
		ctx.Error("Error saving file: "+err.Error(), fasthttp.StatusInternalServerError)
		return
	}

	fullURL := "/uploads/" + newName
	ctx.SetContentType("application/json")
	fmt.Fprintf(ctx, `{"url": "%s"}`, fullURL)
}
