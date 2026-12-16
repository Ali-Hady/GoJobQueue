package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"
)

type JobSubmit struct {
	//JobID          string          `json:"job_id"`
	Priority       int             `json:"priority"`
	MaxAttempts    *int            `json:"max_attempts"` // Pointer to int to allow detection of whether it was set or not
	Endpoint       string          `json:"endpoint"`
	IdempotencyKey string          `json:"idempotency_key"`
	Payload        json.RawMessage `json:"payload"`
}

type Job struct {
	JobID          string          `json:"job_id"`
	Priority       int             `json:"priority"`
	AttemptNumber  int             `json:"attempt_number"`
	MaxAttempts    *int            `json:"max_attempts"` // Pointer to int to allow detection of whether it was set or not
	Endpoint       string          `json:"endpoint"`
	IdempotencyKey string          `json:"idempotency_key"`
	Payload        json.RawMessage `json:"payload"`
}

type JobUpdateRequest struct {
	ResultState     string  `json:"result_state"`
	Outcome         string  `json:"outcome"`
	HandlerResponse *string `json:"handler_response"`
}

var URL = "http://localhost:8080/jobs"
var client = http.Client{
	Timeout: 5 * time.Second,
}

func UpdateQueue(job Job) {
	url := URL + "/" + job.JobID + "/attempts/" + strconv.Itoa(job.AttemptNumber) + "/result"
	fmt.Println(url)
	res := JobUpdateRequest{
		ResultState:     "succeeded",
		Outcome:         "succeeded",
		HandlerResponse: func(s string) *string { return &s }("Job Executed Successfully"),
	}
	data, err := json.Marshal(res)
	if err != nil {
		fmt.Printf("error marshaling json: %v", err)
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		fmt.Printf("error updating job status: %v", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Error doing the req: %v", err)
	}

	defer resp.Body.Close()
	defer io.Copy(io.Discard, io.LimitReader(resp.Body, 60*1024*1024))
	fmt.Printf("response body status code %v\n", resp.StatusCode)
}

func JobPrintHandler(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var j Job
	if err := json.NewDecoder(r.Body).Decode(&j); err != nil {
		http.Error(w, "Invalid Payload", http.StatusBadRequest)
	}

	j.JobID = r.Header.Get("Job-ID")

	w.WriteHeader(http.StatusAccepted)
	fmt.Printf("Job %s got executed\n", j.JobID)
	fmt.Fprintf(w, "Job %s got executed\n", j.JobID)

	UpdateQueue(j)
}

var temp = template.Must(template.New("Job").Parse(`
<!DOCTYPE html>
<html>
<head><title>{{.Title}}</title></head>
<body>
	<p>{{.Message}}</p>
</body>
</html>
`))

func HTMLUpdateHandler(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var job Job
	if err := json.NewDecoder(r.Body).Decode(&job); err != nil {
		http.Error(w, "Invalid Job Payload", http.StatusBadRequest)
	}

	fmt.Printf("job content: %v", job)

	var p map[string]any
	if err := json.Unmarshal(job.Payload, &p); err != nil {
		fmt.Printf("error marshaling nested json (job.payload) %v\n", err)
		fmt.Printf("payload: %s\n", job.Payload)
	}

	job.JobID = r.Header.Get("Job-ID")

	w.WriteHeader(http.StatusAccepted)
	if err := temp.Execute(w, p); err != nil {
		http.Error(w, "invalid html args", http.StatusBadRequest)
	}
	if err := temp.Execute(os.Stdout, p); err != nil {
		fmt.Printf("Error printing html %v", err)
	}

	UpdateQueue(job)
}

func SubmitJobs() {
	jobs := []JobSubmit{
		{
			Priority:       1,
			MaxAttempts:    func(i int) *int { return &i }(5),
			Endpoint:       "http://localhost:5080/message",
			IdempotencyKey: "23",
			Payload: json.RawMessage(`{
				"Title": "First Job Ever",
				"Message": "You should learn to let go. Only then you get what you need"
			}`),
		},
		{
			Priority:       2,
			MaxAttempts:    func(i int) *int { return &i }(3),
			Endpoint:       "http://localhost:5080/printer",
			IdempotencyKey: "22",
		},
		{
			Priority:       3,
			MaxAttempts:    func(i int) *int { return &i }(3),
			Endpoint:       "http://localhost:5080/printer",
			IdempotencyKey: "22",
		},
		{
			Priority:       2,
			MaxAttempts:    func(i int) *int { return &i }(4),
			Endpoint:       "http://localhost:5080/message",
			IdempotencyKey: "25",
			Payload: json.RawMessage(`{
				"Title": "Extra Job",
				"Message": "Golang is cool"
			}`),
		},
		{
			Priority:       3,
			MaxAttempts:    func(i int) *int { return &i }(3),
			Endpoint:       "http://localhost:5080/printer",
			IdempotencyKey: "26",
		},
	}
	for i := range jobs {
		seJob := jobs[i]
		if err := EnqueueJob(URL, seJob, &client); err != nil {
			fmt.Printf("An err occured while enqueuing the job %v", err)
		}
	}
}

func EnqueueJob(url string, job JobSubmit, client *http.Client) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	body, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("failed to marshal job: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("unexpected status %d (%s)",
			resp.StatusCode,
			http.StatusText(resp.StatusCode))
	}

	defer resp.Body.Close()
	defer io.Copy(io.Discard, io.LimitReader(resp.Body, 60*1024))

	return nil
}

func main() {
	go SubmitJobs()

	http.HandleFunc("POST /message", HTMLUpdateHandler)
	http.HandleFunc("POST /printer", JobPrintHandler)

	http.ListenAndServe(":5080", nil)
}
