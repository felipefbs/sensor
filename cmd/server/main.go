package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	influxdb2 "github.com/influxdata/influxdb-client-go/v2"
	"github.com/influxdata/influxdb-client-go/v2/api"
)

type message struct {
	Temperature float32 `json:"temperature"`
	Humidity    float32 `json:"humidity"`
	Sensor      string  `json:"sensor"`
}

func main() {
	bucket := "bucket"
	org := "org"
	token := "Token0=="
	url := "http://influxdb2:8086"

	client := influxdb2.NewClient(url, token)

	writeAPI := client.WriteAPIBlocking(org, bucket)

	mux := http.NewServeMux()

	mux.HandleFunc("/save", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		decoder := json.NewDecoder(r.Body)
		var m message
		err := decoder.Decode(&m)
		if err != nil {
			log.Println(err)
		}
		log.Printf("saving message: %+v", m)
		if err := save(ctx, writeAPI, m); err != nil {
			log.Println(err)
		}
	})

	if err := http.ListenAndServe(":42069", mux); err != nil {
		log.Fatal(err)
	}
}

func save(ctx context.Context, writeAPI api.WriteAPIBlocking, message message) error {
	h := influxdb2.NewPoint("humidity", map[string]string{
		"unit":   "percentage",
		"sensor": message.Sensor,
	}, map[string]any{
		"value": message.Humidity,
	}, time.Now(),
	)

	t := influxdb2.NewPoint("temperature", map[string]string{
		"unit":   "celsius",
		"sensor": message.Sensor,
	}, map[string]any{
		"value": message.Temperature,
	}, time.Now(),
	)

	err := writeAPI.WritePoint(ctx, h)
	if err != nil {
		return err
	}

	err = writeAPI.WritePoint(ctx, t)
	if err != nil {
		return err
	}

	return nil
}
