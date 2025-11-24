package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Flag struct {
	Key         string
	Enabled     bool
	Description string
	CreatedAt   time.Time
}

type FlagProps struct {
	Key         string
	Enabled     bool
	Description string
}

type Response struct {
	Status string `json:"status"`
}

var flags = map[string]*Flag{}

func newFlag(props FlagProps) *Flag {
	f := Flag{
		Key:         props.Key,
		Enabled:     props.Enabled,
		Description: props.Description,
	}
	f.CreatedAt = time.Now()
	flags[props.Key] = &f
	return &f
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		data := Response{
			Status: "OK",
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		err := json.NewEncoder(w).Encode(data)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	})

	mux.HandleFunc("/flags", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			err := json.NewEncoder(w).Encode(flags)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}

		if r.Method == http.MethodPost {
			var fProps FlagProps
			err := json.NewDecoder(r.Body).Decode(&fProps)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			// TODO: should validate if the request body matches FlagProps
			nf := newFlag(fProps)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			err2 := json.NewEncoder(w).Encode(nf)
			if err2 != nil {
				http.Error(w, err2.Error(), http.StatusInternalServerError)
				return
			}
		}
	})

	mux.HandleFunc("GET /flags/{key}", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		if _, ok := flags[key]; !ok {
			w.WriteHeader(http.StatusNotFound)
			err := json.NewEncoder(w).Encode("Flag Key Not Found")
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		err := json.NewEncoder(w).Encode(flags[key])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	})

	mux.HandleFunc("DELETE /flags/{key}", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		if _, ok := flags[key]; ok {
			delete(flags, key)
			w.WriteHeader(http.StatusNoContent)
		} else {
			w.WriteHeader(http.StatusNotFound)
			err := json.NewEncoder(w).Encode("Flag Key Not Found")
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
	})

	fmt.Println("Server listening on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		fmt.Println(err)
	}
}
