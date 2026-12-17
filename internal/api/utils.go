package api

import (
	"encoding/json"
	"net/netip"
	"net/url"
	"strings"
	"uuid"

	"github.com/Ali-Hady/GoJobQueue/internal/queue"
)

func (req *EnqueueRequest) SetDefaultValues() {
	if req.Payload == nil {
		req.Payload = json.RawMessage("{}") // Set to empty JSON object if not provided
	}

	if req.MaxAttempts == nil {
		req.MaxAttempts = &req.defaultMaxAttempts
	}
}

func (req *EnqueueRequest) Validate(allowLocalHosts, AllowAllPorts bool) error {
	if req == nil {
		return &ValidationError{
			Field:   "request",
			Message: "must not be nil",
		}
	}

	if err := ValidateEndpoint(req.Endpoint, allowLocalHosts, AllowAllPorts); err != nil {
		return &ValidationError{Field: "endpoint", Message: err.Error()}
	}

	if req.Priority <= 0 || req.Priority > 3 {
		return &ValidationError{Field: "priority", Message: "must be a non-negative integer between 1 and 3"}
	}
	if *req.MaxAttempts <= 0 || *req.MaxAttempts > 20 {
		return &ValidationError{Field: "max_attempts", Message: "must be a positive integer between 1 and 20"}
	}
	if req.Endpoint == "" {
		return &ValidationError{Field: "endpoint", Message: "must not be empty"}
	}
	if req.IdempotencyKey == "" {
		return &ValidationError{Field: "idempotency_key", Message: "must not be empty"}
	}
	if !json.Valid(req.Payload) {
		return &ValidationError{Field: "payload", Message: "must be valid JSON"}
	}

	return nil
}

func (req *EnqueueRequest) ToJob() queue.Job {
	return queue.Job{
		Priority:       req.Priority,
		MaxAttempts:    *req.MaxAttempts, // ptr to int
		Endpoint:       req.Endpoint,
		IdempotencyKey: req.IdempotencyKey,
		Payload:        req.Payload,
	}
}

func (req *JobUpdateRequest) ToWBArgs(jobID uuid.UUID, attemptNumber int) queue.WriteBackArgs {
	return queue.WriteBackArgs{
		JobID:           jobID,
		AttemptNumber:   attemptNumber,
		ResultState:     req.ResultState,
		Outcome:         req.Outcome,
		HandlerResponse: req.HandlerResponse,
	}
}

func ValidateEndpoint(endpoint string, allowLocalHosts, AllowAllPorts bool) error {
	u, err := url.Parse(endpoint)

	if err != nil {
		return &ValidationError{Field: "endpoint", Message: "must be a valid URL"}
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return &ValidationError{Field: "endpoint", Message: "must be a valid HTTP or HTTPS URL"}
	}

	if u.Host == "" || u.Hostname() == "" {
		return &ValidationError{Field: "endpoint", Message: "must have a valid host"}
	}

	if u.User != nil {
		return &ValidationError{Field: "endpoint", Message: "must not contain user info"}
	}

	if u.Fragment != "" {
		return &ValidationError{Field: "endpoint", Message: "must not contain a fragment"}
	}

	// Normalize the hostname by removing any trailing dot and converting to lowercase
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if host == "" {
		return &ValidationError{Field: "endpoint", Message: "must have a valid host"}
	}

	if allowLocalHosts == false {
		// Block localhost names, including subdomains.
		if host == "localhost" || strings.HasSuffix(host, ".localhost") {
			return &ValidationError{Field: "endpoint", Message: "must not be a localhost URL"}
		}
	}

	if ip, err := netip.ParseAddr(host); err == nil {
		if !IsAllowedDestinationIP(ip) {
			return &ValidationError{Field: "endpoint", Message: "must be a public IP address"}
		}
	}

	if port := u.Port(); port != "" {
		if AllowAllPorts == false {
			switch port {
			case "80", "443":
				// Allowed default HTTP(S) ports.
			default:
				return &ValidationError{Field: "endpoint", Message: "port" + port + " is not allowed"}
			}
		}
	}

	return nil
}

func (req *JobUpdateRequest) Validate(jobId uuid.UUID) error {
	if req == nil {
		return &ValidationError{
			Field:   "request",
			Message: "must not be nil",
		}
	}

	if jobId == uuid.Nil() {
		return &ValidationError{Field: "job_id", Message: "must not be empty"}
	}

	if req.ResultState != queue.JobStateSucceeded &&
		req.ResultState != queue.JobStateFailed {
		return &ValidationError{
			Field:   "result_state",
			Message: "must be either 'succeeded' or 'failed'",
		}
	}

	if req.Outcome != queue.AttemptOutcomeSuccess &&
		req.Outcome != queue.AttemptOutcomeFailed {
		return &ValidationError{
			Field:   "outcome",
			Message: "must be either 'succeeded' or 'failed'",
		}
	}

	if req.HandlerResponse == nil {
		return &ValidationError{
			Field:   "handler_response",
			Message: "must not be nil",
		}
	}

	// Cross-field validation
	if req.ResultState == queue.JobStateSucceeded &&
		req.Outcome != queue.AttemptOutcomeSuccess {
		return &ValidationError{
			Field:   "outcome",
			Message: "must be 'succeeded' when result_state is 'succeeded'",
		}
	}

	if req.ResultState == queue.JobStateFailed &&
		req.Outcome != queue.AttemptOutcomeFailed {
		return &ValidationError{
			Field:   "outcome",
			Message: "must be 'failed' when result_state is 'failed'",
		}
	}

	return nil
}

func IsAllowedDestinationIP(ip netip.Addr) bool {
	if ip.Is4In6() {
		ip = ip.Unmap()
	}

	return ip.IsValid() &&
		ip.IsGlobalUnicast() && // Ensure it's a global unicast address
		!ip.IsPrivate() && // Exclude private IP ranges
		!ip.IsLoopback() && // Exclude loopback addresses
		!ip.IsLinkLocalUnicast() && // Exclude link-local unicast addresses
		!ip.IsLinkLocalMulticast() && // Exclude link-local multicast addresses
		!ip.IsMulticast() && // Exclude multicast addresses
		!ip.IsUnspecified() // Exclude unspecified addresses
}
