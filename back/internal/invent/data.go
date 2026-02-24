package resume

import (
	"context"
	"search-job/internal/models"
	"search-job/pkg/postgres"
)

type Repo struct {
    db *postgres.DB
}

func NewRepo(db *postgres.DB) *Repo {
    return &Repo{db: db}
}

// Получение товара по ID
func (r *Repo) RGetItemById(ctx context.Context, id int) (*models.Item, error) {
    var item models.Item
    query := `SELECT id, user_id, name, sku, barcode, created_at FROM items WHERE id = $1`
    
    err := r.db.QueryRow(ctx, query, id).
        Scan(&item.ID, &item.UserID, &item.Name, &item.SKU, &item.Barcode, &item.CreatedAt)
    
    if err != nil {
        return nil, err
    }
    return &item, nil
}

// Создание нового товара
func (r *Repo) RCreateItem(ctx context.Context, item *models.Item) error {
    query := `INSERT INTO items (name, sku, barcode) VALUES ($1, $2, $3) RETURNING id, created_at`
    
    err := r.db.QueryRow(ctx, query, 
        item.Name,    // $1
        item.SKU,     // $2
        item.Barcode, // $3
    ).Scan(&item.ID, &item.CreatedAt)
    
    if err != nil {
        return err
    }
    return nil
}

func (r *Repo) RGetAllItems(ctx context.Context) ([]models.Item, error) {
    var items []models.Item
    // Берем только те, что не удалены
    query := `SELECT id, user_id, name, sku, barcode, created_at FROM items WHERE deleted_at IS NULL`
    
    rows, err := r.db.Query(ctx, query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    for rows.Next() {
        var item models.Item
        if err := rows.Scan(&item.ID, &item.UserID, &item.Name, &item.SKU, &item.Barcode, &item.CreatedAt); err != nil {
            return nil, err
        }
        items = append(items, item)
    }
    return items, nil
}

func (r *Repo) RUpdateItem(ctx context.Context, item *models.Item) error {
    query := `UPDATE items SET name=$1, barcode=$2, updated_at=now() WHERE id=$3 AND deleted_at IS NULL`
    
    _, err := r.db.Exec(ctx, query, item.Name, item.Barcode, item.ID)
    return err
}

func (r *Repo) RDeleteItem(ctx context.Context, id int) error {
    // Просто ставим метку времени в deleted_at
    query := `UPDATE items SET deleted_at = now() WHERE id = $1`
    
    _, err := r.db.Exec(ctx, query, id)
    return err
}