package dto

import (
	"encoding/json"
	"fmt"
)

type CreateProductRequest struct {
	Name        string   `json:"name"        binding:"required"`
	Description *string  `json:"description"`
	SalePrice   *float64 `json:"sale_price"`
	Price       float64  `json:"price"       binding:"required"`
}

type UpdateProductRequest struct {
	Name        *string  `json:"name,omitempty"        example:"Widget"`
	Description *string  `json:"description,omitempty" example:"A nice widget"`
	SalePrice   *float64 `json:"sale_price,omitempty"  example:"89.99"`
	Price       *float64 `json:"price,omitempty"       example:"99.99"`
}

type ParsedUpdate struct {
	Updates map[string]any
}

func ParseUpdateBody(body []byte) (*ParsedUpdate, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}

	updates := make(map[string]any, len(raw))

	if v, ok := raw["name"]; ok {
		var s string
		if err := json.Unmarshal(v, &s); err != nil {
			return nil, fmt.Errorf("invalid name: %w", err)
		}
		updates["name"] = s
	}

	if v, ok := raw["description"]; ok {
		if string(v) == "null" {
			updates["description"] = nil
		} else {
			var s string
			if err := json.Unmarshal(v, &s); err != nil {
				return nil, fmt.Errorf("invalid description: %w", err)
			}
			updates["description"] = s
		}
	}

	if v, ok := raw["sale_price"]; ok {
		if string(v) == "null" {
			updates["sale_price"] = nil
		} else {
			var f float64
			if err := json.Unmarshal(v, &f); err != nil {
				return nil, fmt.Errorf("invalid sale_price: %w", err)
			}
			updates["sale_price"] = f
		}
	}

	if v, ok := raw["price"]; ok {
		var f float64
		if err := json.Unmarshal(v, &f); err != nil {
			return nil, fmt.Errorf("invalid price: %w", err)
		}
		updates["price"] = f
	}

	return &ParsedUpdate{Updates: updates}, nil
}

type CreateProductData struct {
	Data1 string `json:"data1"`
	Data2 string `json:"data2"`
}

// CreateProductResponse is the typed success response for POST /product.
// Used only in Swagger annotations — the handler returns DataResponse at runtime.
type CreateProductResponse struct {
	Successful bool              `json:"successful"`
	ErrorCode  string            `json:"error_code"`
	Data       CreateProductData `json:"data"`
}

type Response struct {
	Successful bool   `json:"successful"`
	ErrorCode  string `json:"error_code"`
}

type DataResponse struct {
	Successful bool   `json:"successful"`
	ErrorCode  string `json:"error_code"`
	Data       any    `json:"data"`
}
