package main

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type SearchRequest struct {
	Query string `json:"query"`
}

type RustFaq struct {
	ID      int     `json:"id"`
	Title   string  `json:"title"`
	Body    string  `json:"body"`
	Snippet string  `json:"snippet"`
	Score   float32 `json:"score"`
}

type RustSearchResponse struct {
	Faqs []RustFaq `json:"faqs"`
}

type AnswerRequest struct {
	Query  string  `json:"query"`
	TopDoc RustFaq `json:"top_doc"`
}

type AnswerResponse struct {
	Answer string `json:"answer"`
}

type ApiResponse struct {
	RequestID string   `json:"request_id"`
	Answer    string   `json:"answer"`
	Faqs      []RustFaq `json:"faqs"`
	LatencyMs int64    `json:"latency_ms"`
}

func main() {
	http.HandleFunc("/api/search", handleSearch)
	log.Println("Go gateway running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handleSearch(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	var req SearchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	// call rust search service
	rustResp, err := callRustSearch(req.Query)
	if err != nil || len(rustResp.Faqs) == 0 {
		http.Error(w, "search failed", http.StatusBadGateway)
		return
	}
	top := rustResp.Faqs[0]

	// call Python answer service
	ans, err := callPythonAnswer(req.Query, top)
	if err != nil {
		http.Error(w, "answer failed", http.StatusBadGateway)
		return
	}

	resp := ApiResponse{
		RequestID: time.Now().Format("20060102-150405.000"),
		Answer:    ans.Answer,
		Faqs:      rustResp.Faqs,
		LatencyMs: time.Since(start).Milliseconds(),
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func callRustSearch(query string) (*RustSearchResponse, error) {
	body, _ := json.Marshal(SearchRequest{Query: query})
	resp, err := http.Post("http://localhost:4000/search", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result RustSearchResponse
	err = json.NewDecoder(resp.Body).Decode(&result)
	return &result, err
}

func callPythonAnswer(query string, top RustFaq) (*AnswerResponse, error) {
	req := AnswerRequest{Query: query, TopDoc: top}
	body, _ := json.Marshal(req)
	resp, err := http.Post("http://localhost:5000/answer", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result AnswerResponse
	err = json.NewDecoder(resp.Body).Decode(&result)
	return &result, err
}
