package adapters

import (
	"context"
	"database/sql"
	"time"
)

type HistoryItem struct {
	ID          string    `json:"transfer_id"`
	Source      string    `json:"source_account_id"`
	Destination string    `json:"destination_account_id"`
	Amount      int64     `json:"amount_vnd"`
	Currency    string    `json:"currency"`
	Reversal    string    `json:"reversal_of,omitempty"`
	Created     time.Time `json:"created_at"`
}

type HistoryPage struct {
	Items []HistoryItem `json:"items"`
	Next  string        `json:"next_cursor,omitempty"`
}

// History resolves the cursor within the same ownership scope as the page.
// No records leave the process until the access audit and its outbox commit.
func (s *Store) History(ctx context.Context, actor, digest, cursor string) (HistoryPage, error) {
	var empty HistoryPage
	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return empty, err
	}
	defer tx.Rollback()
	var active bool
	err = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT FROM clients WHERE id=$1 AND active AND key_digest=$2 AND role IN ('operator','admin'))", actor, digest).Scan(&active)
	if err != nil {
		return empty, err
	}
	if !active {
		return empty, sql.ErrNoRows
	}
	rows, err := tx.QueryContext(ctx, `WITH visible AS NOT MATERIALIZED (
 SELECT t.* FROM transfers t JOIN accounts a ON a.id=t.source WHERE a.owner_id=$1
)
SELECT id,source,destination,amount,currency,coalesce(reversal_of::text,''),created_at
FROM visible WHERE $2::text='' OR (created_at,id) < (
 SELECT created_at,id FROM visible WHERE id=NULLIF($2,'')::uuid
)
ORDER BY created_at DESC,id DESC LIMIT 21`, actor, cursor)
	if err != nil {
		return empty, err
	}
	defer rows.Close()
	page := HistoryPage{Items: make([]HistoryItem, 0, 21)}
	for rows.Next() {
		var item HistoryItem
		if err = rows.Scan(&item.ID, &item.Source, &item.Destination, &item.Amount, &item.Currency, &item.Reversal, &item.Created); err != nil {
			return empty, err
		}
		page.Items = append(page.Items, item)
	}
	if err = rows.Err(); err != nil {
		return empty, err
	}
	if len(page.Items) > 20 {
		page.Items = page.Items[:20]
		page.Next = page.Items[19].ID
	}
	if err = s.record(ctx, tx, actor, "history", "ALLOWED", "HISTORY_READ", ""); err != nil {
		return empty, err
	}
	if err = tx.Commit(); err != nil {
		return empty, err
	}
	return page, nil
}
