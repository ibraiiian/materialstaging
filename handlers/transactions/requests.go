package transactions

import (
	"context"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/services/cashier"
	"app/services/categorizer"
)

// TransactionForm validates input for creating or updating a fast-cashier transaction.
type TransactionForm struct {
	Name     string  `json:"name"`
	Size     string  `json:"size"`
	Unit     string  `json:"unit"`
	Category string  `json:"category"`
	Qty      float64 `json:"qty"`
	Price    int64   `json:"price"`
}

// Rules defines validation rules for TransactionForm.
func (f *TransactionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255), rule.Func(func(ctx context.Context, field validation.Field) error {
			if strings.TrimSpace(field.String()) == "" {
				return field.Fail("Nama barang wajib diisi.")
			}
			return nil
		})),
		rule.Field(&f.Size, rule.Max(100)),
		rule.Field(&f.Unit, rule.Max(50)),
		rule.Field(&f.Category, rule.In(categorizer.Categories...)),
		rule.Field(&f.Qty, rule.Required, rule.Func(func(ctx context.Context, field validation.Field) error {
			if f.Qty <= 0 {
				return field.Fail("Qty harus lebih besar dari 0.")
			}
			return nil
		})),
		rule.Field(&f.Price, rule.Required, rule.Min(1)),
	)
}

func (f *TransactionForm) toInput() cashier.TransactionInput {
	return cashier.TransactionInput{
		Name:     f.Name,
		Size:     f.Size,
		Unit:     f.Unit,
		Category: f.Category,
		Qty:      f.Qty,
		Price:    f.Price,
	}
}
