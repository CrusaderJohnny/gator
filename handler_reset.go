package main

import (
	"context"
	"fmt"
)

func handlerResetDB(s *state, cmd command) error {
	err := s.db.DeleteUsers(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't delete users: %w", err)
	}
	fmt.Println("Users deleted successfully")
	return nil
}
