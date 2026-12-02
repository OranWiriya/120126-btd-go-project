package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type Bakery struct {
	BakeryID   int       `json:"bakeryid"`
	BakeryName string    `json:"bakeryname"`
	Price      float64   `json:"price"`
	BestBefore string    `json:"bestbefore"`
	CreatedAt  time.Time `json:"created_at"`
}

var Db *sql.DB

const bakeriesBasePath = "bakery"
const basePath = "/api"

func setupDB() {
	var err error
	Db, err = sql.Open("mysql", "root@tcp(127.0.0.1:3306)/btd-go-projectdb?parseTime=true")
	if err != nil {
		fmt.Println("failed to connect")
		log.Fatal(err)
	}

	fmt.Println("connect successfully", Db)
	Db.SetConnMaxIdleTime(time.Minute * 3)
	Db.SetMaxOpenConns(10)
	Db.SetMaxIdleConns(10)

}

func getBakery(bakeryid int) (*Bakery, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	row := Db.QueryRowContext(ctx, `SELECT
	bakeryid, bakeryname, price, bestbefore, created_at 
	FROM bakerytable
	WHERE bakeryid = ?`, bakeryid)

	bakery := &Bakery{}
	err := row.Scan(&bakery.BakeryID, &bakery.BakeryName, &bakery.Price, &bakery.BestBefore, &bakery.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	} else if err != nil {
		log.Println(err)
		return nil, err
	}

	return bakery, nil
}

func getBakeryList() ([]Bakery, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	results, err := Db.QueryContext(ctx, `
	SELECT bakeryid, bakeryname, price, bestbefore, created_at 
	FROM bakerytable 
	`)
	if err != nil {
		log.Println(err.Error())
		return nil, err
	}
	defer results.Close()
	bakeryList := make([]Bakery, 0)
	if results.Err() != nil {
		log.Println(results.Err().Error())
		return nil, results.Err()
	}
	for results.Next() {
		var bakery Bakery
		err := results.Scan(&bakery.BakeryID, &bakery.BakeryName, &bakery.Price, &bakery.BestBefore, &bakery.CreatedAt)
		if err != nil {
			return nil, err
		}
		bakeryList = append(bakeryList, bakery)
	}
	return bakeryList, nil
}

func insertProduct(bakery Bakery) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	result, err := Db.ExecContext(ctx, `
	INSERT INTO bakerytable
(bakeryid,
bakeryname,
price,
bestbefore,
created_at) VALUE (?,?,?,?,?)`,
		bakery.BakeryID,
		bakery.BakeryName,
		bakery.Price,
		bakery.BestBefore,
		bakery.CreatedAt)
	if err != nil {
		log.Println(err.Error())
		return 0, err
	}
	insertID, err := result.LastInsertId()
	if err != nil {
		log.Println(err.Error())
		return 0, err
	}
	return int(insertID), nil
}

func removeBakery(bakeryID int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, err := Db.ExecContext(ctx, `
	DELETE FROM bakerytable where bakeryid = ?`, bakeryID)
	if err != nil {
		log.Println(err.Error())
		return err
	}
	return nil
}

func handleBakeries(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		bakeryList, err := getBakeryList()
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		j, err := json.Marshal(bakeryList)
		if err != nil {
			log.Fatal(err)
		}
		_, err = w.Write(j)
		if err != nil {
			log.Fatal(err)
		}

	case http.MethodPost:
		var bakery Bakery
		err := json.NewDecoder(r.Body).Decode(&bakery)
		if err != nil {
			log.Print(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		bakery.CreatedAt = time.Now()
		fmt.Println("CreatedAt:", bakery.CreatedAt)
		bakeryID, err := insertProduct(bakery)
		if err != nil {
			log.Print(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintf(w, `{"bakeryid": %d}`, bakeryID)
	case http.MethodOptions:
		return
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}

}

func handleBakery(w http.ResponseWriter, r *http.Request) {
	urlPathSegments := strings.Split(r.URL.Path, fmt.Sprintf("%s/", bakeriesBasePath))
	if len(urlPathSegments[1:]) > 1 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	bakeryID, err := strconv.Atoi(urlPathSegments[len(urlPathSegments)-1])
	if err != nil {
		log.Println(err)
		w.WriteHeader(http.StatusNotFound)
		return
	}
	switch r.Method {
	case http.MethodGet:
		bakery, err := getBakery(bakeryID)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if bakery == nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		j, err := json.Marshal(bakery)
		if err != nil {
			log.Print(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, err = w.Write(j)
		if err != nil {
			log.Fatal(err)
		}
	case http.MethodDelete:
		err := removeBakery(bakeryID)
		if err != nil {
			log.Print(err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func enableCorsMiddleware(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Access-Control-Allow_Origin", "*")
		w.Header().Add("Access-Control-Allow_Methods", "POST, GET, OPTIONS, PUT, DELETE")
		w.Header().Add("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Authorization, X-Requested-With")
		handler.ServeHTTP(w, r)

	})
}

func setupRoutes(apiBasePath string) {
	bakeriesHandler := http.HandlerFunc(handleBakeries)
	bakeryHandler := http.HandlerFunc(handleBakery)
	http.Handle(fmt.Sprintf("%s/%s", apiBasePath, bakeriesBasePath), enableCorsMiddleware(bakeriesHandler))
	http.Handle(fmt.Sprintf("%s/%s/", apiBasePath, bakeriesBasePath), enableCorsMiddleware(bakeryHandler))
}

func main() {
	setupDB()
	setupRoutes(basePath)
	log.Fatal(http.ListenAndServe(":5050", nil))
}
