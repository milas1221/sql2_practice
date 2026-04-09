package simpleconnection

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func CheckConnection() (){

	ctx := context.Background()

	
	conn, err := pgx.Connect(ctx, "postgres://postgres:s9002778533@localhost:5432/postgres")
	if err != nil{
		panic(err)
	}

	if err := conn.Ping(ctx); err != nil{ //Ping - тестовый запрос в бд, проверяет подключение
		panic(err)
	}

	fmt.Println("Подключение к бд прошло успешно")
}