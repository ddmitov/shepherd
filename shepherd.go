package main

import (
    "bufio"
    "flag"
    "fmt"
    "io"
    "os/exec"
    "sync"
    "syscall"
    "os"
    "time"
)

var lastActivity time.Time


func applicationOutputReader(reader io.Reader, waitGroup *sync.WaitGroup) {
    scanner := bufio.NewScanner(reader)

    for scanner.Scan() {
        lastActivity = time.Now()
    }

    waitGroup.Done()
}


func applicationProcessStarter(command string, commandArguments []string) (*exec.Cmd, error) {
    applicationProcess := exec.Command(command, commandArguments...)

    // Create pipes for reading stdout and stderr data:
    stdout, stdoutError := applicationProcess.StdoutPipe()

    if stdoutError != nil {
        return nil, fmt.Errorf("Failed to create stdout pipe: %v", stdoutError)
    }

    stderr, stderrError := applicationProcess.StderrPipe()

    if stderrError != nil {
        return nil, fmt.Errorf("Failed to create stderr pipe: %v", stderrError)
    }

    // Start goroutines to monitor output:
    var waitGroup sync.WaitGroup

    waitGroup.Add(2)

    go applicationOutputReader(stdout, &waitGroup)
    go applicationOutputReader(stderr, &waitGroup)

    // Start the application process:
    if applicationError := applicationProcess.Start(); applicationError != nil {
        return nil, fmt.Errorf("Failed to start application: %v", applicationError)
    }

    // Start a goroutine to wait for output processing to complete:
    go func() {
        waitGroup.Wait()
    }()

    return applicationProcess, nil
}


func main() {
    var inactivityCheckIntervalSeconds = flag.Int("check", 1, "inactivity check interval in seconds")
    var timeoutSeconds = flag.Int("timeout", 600, "inactivity timeout in seconds")
    var applicationCommand = flag.String("command", "", "application command (REQUIRED)")

    flag.Parse()

    if *inactivityCheckIntervalSeconds <= 0 {
        fmt.Printf("Error: -check parameter must be greater than zero.\n")
        os.Exit(1)
    }

    if *timeoutSeconds <= 0 {
        fmt.Printf("Error: -timeout parameter must be greater than zero.\n")
        os.Exit(1)
    }

    if *inactivityCheckIntervalSeconds > *timeoutSeconds {
        fmt.Printf("Error: -check parameter must be less than or equal to -timeout parameter.\n")
        os.Exit(1)
    }

    if *applicationCommand == "" {
        fmt.Printf("Error: -command parameter is required.\n")
        os.Exit(1)
    }

    fmt.Printf("Starting payload application using the command: %s\n", *applicationCommand)

    fmt.Printf("Inactivity check interval in seconds: %d\n", *inactivityCheckIntervalSeconds)
    fmt.Printf("Inactivity timeout in seconds: %d\n", *timeoutSeconds)

    // Start the application process:
    application, applicationError := applicationProcessStarter("bash", []string{"-c", *applicationCommand})

    if applicationError != nil {
        return
    }

    lastActivity = time.Now()

    fmt.Printf("Payload application PID: %d\n", application.Process.Pid)

    // Start a goroutine to monitor inactivity:
    go func() {
        for {
            if time.Since(lastActivity).Seconds() > float64(*timeoutSeconds) {
                fmt.Printf("The payload application is inactive for more than %d seconds, going to stop it and exit.\n", *timeoutSeconds)
                application.Process.Signal(syscall.SIGINT)
            }

            time.Sleep(time.Duration(*inactivityCheckIntervalSeconds) * time.Second)
        }
    }()

    // Wait for the application process to complete:
    done := make(chan bool)

    go func() {
        application.Wait()
        done <- true
    }()

    select {
        case <-done:
            os.Exit(0)
    }
}
