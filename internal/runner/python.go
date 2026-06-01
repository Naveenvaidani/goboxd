package runner

import (
    "context"
    "io/ioutil"
    "os"
    "os/exec"
    "path/filepath"
    "strings"
    "time"
)

func RunPython(source string, stdin string) (string, error) {
    dir, err := os.MkdirTemp("", "goboxd_py_*")
    if err != nil {
        return "", err
    }
    defer os.RemoveAll(dir)

    file := filepath.Join(dir, "solution.py")
    if err := ioutil.WriteFile(file, []byte(source), 0644); err != nil {
        return "", err
    }

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    // prefer python3
    python := "python3"
    if _, err := exec.LookPath(python); err != nil {
        python = "python"
    }

    cmd := exec.CommandContext(ctx, python, file)
    if stdin != "" {
        cmd.Stdin = strings.NewReader(stdin)
    }
    out, err := cmd.CombinedOutput()
    return string(out), err
}
