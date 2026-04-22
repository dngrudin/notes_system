package mongodb

import (
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/dngrudin/notes_system/notes_service/pkg/logger"

	"context"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

type Params struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

type MongoDB struct {
	client *mongo.Client
	db     *mongo.Database
	mu     sync.RWMutex
}

func New(ctx context.Context, params Params) (*MongoDB, error) {
	log := slog.Default().With(slog.String("storage", "New"))

	uri := fmt.Sprintf("mongodb://%s:%s", params.Host, params.Port)
	clientOptions := options.Client().ApplyURI(uri).SetAuth(options.Credential{
		Username:   params.User,
		Password:   params.Password,
		AuthSource: params.DBName,
	})

	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		log.Error("MongoDB connection error", logger.Err(err))
		return nil, fmt.Errorf("MongoDB connection error: %w", err)
	}

	pingCtx, pingCancel := context.WithTimeout(ctx, 2*time.Second)
	defer pingCancel()

	if err = client.Ping(pingCtx, readpref.Primary()); err != nil {
		client.Disconnect(ctx)
		log.Error("MongoDB ping error", logger.Err(err))
		return nil, fmt.Errorf("MongoDB ping error: %w", err)
	}

	db := client.Database(params.DBName)

	return &MongoDB{client: client, db: db}, nil
}

func (s *MongoDB) GetCollection(name string) *mongo.Collection {
	return s.db.Collection(name)
}
