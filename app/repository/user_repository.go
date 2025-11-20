package repository

import (
    "TUGAS_CRUD/app/model"
    "TUGAS_CRUD/database"
)

func GetUserByUsername(username string) (*model.User, error) {
    var u model.User
    row := database.DB.QueryRow(`
        SELECT id, username, password, role, alumni_id 
        FROM users 
        WHERE username = $1
    `, username)

    if err := row.Scan(&u.ID, &u.Username, &u.Password, &u.Role, &u.AlumniID); err != nil {
        return nil, err
    }
    return &u, nil
}
