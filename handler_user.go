package main

import "fmt"

func handlerLogin(s *state, cmd command) error {
    if len(cmd.arguments) == 0 {
        return fmt.Errorf("No arguments were passed")
    } else if len(cmd.arguments) > 1 {
        return fmt.Errorf("login expects only one argument")
    }
    if err := s.config.SetUser(cmd.arguments[0]); err != nil {
        return fmt.Errorf("error at setting the username: %v", err)
    }
    fmt.Printf("username set to: %v", s.config.Username)
    return nil
}