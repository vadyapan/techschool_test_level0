package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	log "github.com/sirupsen/logrus"
	"github.com/vadyapan/techschool_test_level0/backend/internal/adapter/cache"
	"github.com/vadyapan/techschool_test_level0/backend/internal/domain"
)

type Config struct {
	User     string `envconfig:"POSTGRES_USER"     required:"true"`
	Password string `envconfig:"POSTGRES_PASSWORD" required:"true"`
	Port     string `envconfig:"POSTGRES_PORT"     required:"true"`
	Host     string `envconfig:"POSTGRES_HOST"     required:"true"`
	DBName   string `envconfig:"POSTGRES_DB_NAME"  required:"true"`
	SSLMode  string `default:"disable" envconfig:"POSTGRES_SSL_MODE"`
}

type Pool struct {
	db *pgxpool.Pool
}

func New(ctx context.Context, c Config) (*Pool, error) {
	connString := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		c.User,
		c.Password,
		c.Host,
		c.Port,
		c.DBName,
		c.SSLMode,
	)

	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		log.Fatal("Unable to connect to database:", err)
	}

	if err := pool.Ping(ctx); err != nil {
		log.Fatal("unable to ping database:", err)
	}

	log.Warn("connected to PostgreSQL database")

	return &Pool{
		db: pool,
	}, nil
}

func (p *Pool) InsertOrder(ctx context.Context, order domain.Order) error {
	tx, err := p.db.BeginTx(ctx, pgx.TxOptions{
		IsoLevel: pgx.Serializable,
	})
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(ctx); rollbackErr != nil {
				log.Printf("warning: failed to rollback transaction: %v", rollbackErr)
			}
		}
	}()

	currentTime := time.Now()

	_, err = tx.Exec(ctx, `
        INSERT INTO svc.orders (
            order_uid, track_number, entry, locale, internal_signature,
            customer_id, delivery_service, shardkey, sm_id, date_created,
            oof_shard, created_at
        ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
        ON CONFLICT (order_uid) DO NOTHING
    `,
		order.OrderUID, order.TrackNumber, order.Entry, order.Locale, order.InternalSign,
		order.CustomerID, order.DeliveryService, order.ShardKey, order.SmID, order.DateCreated,
		order.OofShard, currentTime,
	)
	if err != nil {
		return fmt.Errorf("failed to insert into orders: %w", err)
	}

	_, err = tx.Exec(ctx, `
        INSERT INTO svc.deliveries (
            order_uid, name, phone, zip, city, address, region, email
        ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
        ON CONFLICT (order_uid) DO UPDATE SET
            name = EXCLUDED.name,
            phone = EXCLUDED.phone,
            zip = EXCLUDED.zip,
            city = EXCLUDED.city,
            address = EXCLUDED.address,
            region = EXCLUDED.region,
            email = EXCLUDED.email
    `,
		order.OrderUID, order.Delivery.Name, order.Delivery.Phone, order.Delivery.Zip,
		order.Delivery.City, order.Delivery.Address, order.Delivery.Region, order.Delivery.Email,
	)
	if err != nil {
		return fmt.Errorf("failed to insert into deliveries: %w", err)
	}

	_, err = tx.Exec(ctx, `
        INSERT INTO svc.payments (
            order_uid, transaction, request_id, currency, provider, amount,
            payment_dt, bank, delivery_cost, goods_total, custom_fee
        ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
        ON CONFLICT (order_uid) DO UPDATE SET
            transaction = EXCLUDED.transaction,
            request_id = EXCLUDED.request_id,
            currency = EXCLUDED.currency,
            provider = EXCLUDED.provider,
            amount = EXCLUDED.amount,
            payment_dt = EXCLUDED.payment_dt,
            bank = EXCLUDED.bank,
            delivery_cost = EXCLUDED.delivery_cost,
            goods_total = EXCLUDED.goods_total,
            custom_fee = EXCLUDED.custom_fee
    `,
		order.OrderUID, order.Payment.Transaction, order.Payment.RequestID, order.Payment.Currency,
		order.Payment.Provider, order.Payment.Amount, order.Payment.PaymentDT, order.Payment.Bank,
		order.Payment.DeliveryCost, order.Payment.GoodsTotal, order.Payment.CustomFee,
	)
	if err != nil {
		return fmt.Errorf("failed to insert into payments: %w", err)
	}

	batch := &pgx.Batch{}

	for _, item := range order.Items {
		batch.Queue(`
            INSERT INTO svc.items (
                order_uid, chrt_id, track_number, price, rid, name, sale,
                size, total_price, nm_id, brand, status, created_at
            ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
        `,
			order.OrderUID, item.ChrtID, item.TrackNumber, item.Price, item.Rid, item.Name,
			item.Sale, item.Size, item.TotalPrice, item.NmID, item.Brand, item.Status, currentTime,
		)
	}

	br := tx.SendBatch(ctx, batch)
	defer br.Close()

	for range order.Items {
		_, err := br.Exec()
		if err != nil {
			return fmt.Errorf("failed to insert item: %w", err)
		}
	}

	if err := br.Close(); err != nil {
		return fmt.Errorf("failed to close batch: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (p *Pool) LoadCacheFromDB(ctx context.Context, cache *cache.OrderCache) error {
	tx, err := p.db.BeginTx(ctx, pgx.TxOptions{
		IsoLevel:   pgx.ReadCommitted,
		AccessMode: pgx.ReadOnly,
	})
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer func() {
		if err != nil {
			rollbackErr := tx.Rollback(ctx)
			if rollbackErr != nil {
				log.Printf("failed to rollback transaction: %v", rollbackErr)
			}
		}
	}()

	query := `
        SELECT row_to_json(o_full) AS order_json
        FROM (
            SELECT 
                o.order_uid,
                o.track_number,
                o.entry,
                o.locale,
                o.internal_signature,
                o.customer_id,
                o.delivery_service,
                o.shardkey,
                o.sm_id,
                o.date_created,
                o.oof_shard,
                (
                    SELECT row_to_json(d)
                    FROM svc.deliveries d
                    WHERE d.order_uid = o.order_uid
                ) AS delivery,
                (
                    SELECT row_to_json(p)
                    FROM svc.payments p
                    WHERE p.order_uid = o.order_uid
                ) AS payment,
                (
                    SELECT COALESCE(json_agg(row_to_json(i)), '[]')
                    FROM svc.items i
                    WHERE i.order_uid = o.order_uid
                ) AS items
            FROM svc.orders o
        ) o_full
    `

	rows, err := tx.Query(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to execute query: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var orderJSON []byte
		if err := rows.Scan(&orderJSON); err != nil {
			return fmt.Errorf("failed to scan row: %w", err)
		}

		var order domain.Order
		if err := json.Unmarshal(orderJSON, &order); err != nil {
			return fmt.Errorf("failed to unmarshal order: %w", err)
		}

		cache.Set(order)
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("rows iteration error: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (p *Pool) GetOrder(ctx context.Context, orderUID string) (domain.Order, error) {
	var o domain.Order

	tx, err := p.db.BeginTx(ctx, pgx.TxOptions{
		IsoLevel:   pgx.ReadCommitted,
		AccessMode: pgx.ReadOnly,
	})
	if err != nil {
		return o, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		}
	}()

	row := tx.QueryRow(ctx, `
        SELECT row_to_json(o_full) AS order_json
        FROM (
            SELECT 
                o.order_uid, o.track_number, o.entry, o.locale, 
                o.internal_signature, o.customer_id, o.delivery_service, 
                o.shardkey, o.sm_id, o.date_created, o.oof_shard,
                (
                    SELECT row_to_json(d)
                    FROM svc.deliveries d
                    WHERE d.order_uid = o.order_uid
                ) AS delivery,
                (
                    SELECT row_to_json(p)
                    FROM svc.payments p
                    WHERE p.order_uid = o.order_uid
                ) AS payment,
                (
                    SELECT COALESCE(json_agg(row_to_json(i)), '[]')
                    FROM svc.items i
                    WHERE i.order_uid = o.order_uid
                ) AS items
            FROM svc.orders o
            WHERE o.order_uid = $1
        ) o_full
    `, orderUID)

	var orderJSON []byte
	if err := row.Scan(&orderJSON); err != nil {
		return o, fmt.Errorf("failed to scan order JSON: %w", err)
	}

	if err := json.Unmarshal(orderJSON, &o); err != nil {
		return o, fmt.Errorf("failed to unmarshal order: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return o, fmt.Errorf("failed to commit transaction: %w", err)
	}

	log.Warnf("get order %s from DB", orderUID)
	return o, nil
}

func (p *Pool) Close() {
	p.db.Close()
}
