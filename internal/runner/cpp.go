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

func RunCPP(source string, stdin string) (string, error) {
    dir, err := os.MkdirTemp("", "goboxd_cpp_*")
    if err != nil {
        return "", err
    }
    defer os.RemoveAll(dir)

    src := filepath.Join(dir, "solution.cpp")
    if err := ioutil.WriteFile(src, []byte(source), 0644); err != nil {
        return "", err
    }

    bin := filepath.Join(dir, "solution")
    ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
    defer cancel()

    cmd := exec.CommandContext(ctx, "g++", "-O2", "-std=gnu++17", src, "-o", bin)
    if out, err := cmd.CombinedOutput(); err != nil {
        return string(out), err
    }

    run := exec.CommandContext(ctx, bin)
    if stdin != "" {
        run.Stdin = strings.NewReader(stdin)
    }
    out, err := run.CombinedOutput()
    return string(out), err
}
