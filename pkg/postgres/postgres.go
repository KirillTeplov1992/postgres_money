package postgres

import (
	"context"
	"fmt"

	_ "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct{
	DB *pgxpool.Pool
	config *Config
}

func NewStore(config *Config) *Store{
	return &Store{
		config: config,
	}
}

func (s *Store) Open() error{

	DBURL := fmt.Sprintf("postgres://%s:%s@localhost:%s/%s", s.config.User, s.config.Password, s.config.LocalHost, s.config.DBName)

	db, err := pgxpool.New(context.Background(), DBURL)
	if err != nil{
		return err
	}

	if err = db.Ping(context.Background()); err != nil{
		return err
	}

	s.DB = db

	return nil
}

func (s *Store) Close(){
	s.DB.Close()
}