package api

import (
    "encoding/json"
    "net/http"
    "strings"

    "goboxd/internal/runner"
    "goboxd/internal/validator"
)

func Healthz(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    w.Write([]byte(`{"status":"ok"}`))
}

func RunCode(w http.ResponseWriter, r *http.Request) {
    var req RunRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "bad json", http.StatusBadRequest)
        return
    }

    if err := validator.ValidateRun(req.Language, req.Source); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    type TestResult struct {
        Stdin string `json:"stdin"`
        Expected string `json:"expected"`
        Got string `json:"got"`
        Passed bool `json:"passed"`
        Error string `json:"error,omitempty"`
    }

    results := make([]TestResult, 0, len(req.Tests))
    overallPassed := true

    for _, t := range req.Tests {
        var out string
        var runErr error
        switch req.Language {
        case "py3":
            out, runErr = runner.RunPython(req.Source, t.Stdin)
        case "cpp":
            out, runErr = runner.RunCPP(req.Source, t.Stdin)
        default:
            runErr = nil
        }

        passed := runErr == nil && strings.TrimSpace(out) == strings.TrimSpace(t.ExpectedStdout)
        if !passed {
            overallPassed = false
        }

        tr := TestResult{
            Stdin: t.Stdin,
            Expected: t.ExpectedStdout,
            Got: out,
            Passed: passed,
        }
        if runErr != nil {
            tr.Error = runErr.Error()
        }
        results = append(results, tr)
    }

    resp := map[string]interface{}{
        "status": func() string { if overallPassed { return "passed" }; return "failed" }(),
        "results": results,
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(resp)
}
