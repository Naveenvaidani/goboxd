package api

type Test struct {
    Stdin string `json:"stdin"`
    ExpectedStdout string `json:"expected_stdout"`
}

type RunRequest struct {
    Language string `json:"language"`
    Source string `json:"source"`
    Tests []Test `json:"tests"`
}
