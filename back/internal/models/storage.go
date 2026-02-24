package models

import "time"

type Item struct {
    ID        int        `json:"id" db:"id"`
    UserID    int64      `json:"user_id" db:"user_id"` 
    Name      string     `json:"name" db:"name"`
    SKU       string     `json:"sku" db:"sku"`
    Barcode   string     `json:"barcode" db:"barcode"`
    CreatedAt time.Time  `json:"created_at" db:"created_at"`
    UpdatedAt time.Time  `json:"updated_at" db:"updated_at"`
    DeletedAt *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
}
