package main

// import (
// 	"database/sql"
// 	"encoding/json"
// 	"fmt"

// 	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/user"
// 	jwt "github.com/golang-jwt/jwt/v5"
// 	"golang.org/x/crypto/bcrypt"
// )

// const (
// 	bcryptCost = 10
// )

// func main() {
// 	// gin.SetMode(gin.TestMode)
// 	// var err error
// 	// db, err := database.Connect("postgres://root:12345@localhost:5432/myapp?sslmode=disable")
// 	// if err != nil {
// 	// 	log.Fatal("Error Connecting with DB : " + err.Error())
// 	// }
// 	// defer db.Close()
// 	fmt.Println(jwt.GetAlgorithms())

// 	// {
// 	// userRepo := user.NewUserRepository(db)
// 	// userService := user.NewUserService(userRepo)
// 	// userHandler := user.NewUserHandler(userService)
// 	// GetUserById(db, "abc123", user)
// 	// }

// 	// {
// 	// 	var req user.CreateUserRequest
// 	// 	var resp user.CreateUserResponse
// 	//
// 	// 	req.Username = "username10"
// 	// 	req.Name = "name10"
// 	// 	req.Email = "name10@domain.in"
// 	// 	req.Role = "reporting_lead"
// 	// 	req.Password = "123456"
// 	//
// 	// 	err = RegisterUser(db, req, &resp)
// 	// 	if err != nil {
// 	// 		fmt.Println("error: " + err.Error())
// 	// 	}
// 	// 	u, _ := json.Marshal(resp)
// 	// 	fmt.Println("response: " + string(u))
// 	// }

// 	// {
// 	// body := `{"username": "username5", "name": "name5", "email": "name5@domain.in", "role": "reporting_lead", "password": "Example-password-123!"}`
// 	// recorder := httptest.NewRecorder()
// 	// ctx, _ := gin.CreateTestContext(recorder)
// 	// ctx.Request = httptest.NewRequest(
// 	// 	http.MethodPost,
// 	// 	"/auth/register",
// 	// 	strings.NewReader(body),
// 	// )
// 	// ctx.Request.Header.Set("Content-Type", "application/json")
// 	// userHandler.RegisterUser(ctx)
// 	// fmt.Println("Status:", recorder.Code)
// 	// fmt.Println("Response:", recorder.Body.String())
// 	// }
// }

// func GetUserById(db *sql.DB, id string, user user.User) {
// 	err := db.QueryRow("SELECT username, name, email, role FROM users where username = $1", id).Scan(&user.Username, &user.Name, &user.Email, &user.Role)
// 	if err != nil {
// 		fmt.Printf("error: %s", err.Error())
// 	}
// 	u, err := json.Marshal(user)
// 	fmt.Println(string(u))
// }

// func CreateUser(db *sql.DB, u user.User) {
// 	query := "INSERT INTO users (username, name, email, role, password_hash) VALUES ($1, $2, $3, $4, $5)"
// 	// // id, username, name, email, role, password_hash, created_at, updated_at
// 	// var res user.User
// 	// err := db.QueryRow(query, u.Username, u.Name, u.Email, u.Role, u.PasswordHash).Scan(&res.ID, &res.Username, &res.Name, &res.Email, &res.Role, &res.PasswordHash, &res.CreatedAt, &res.UpdatedAt)
// 	// if err != nil {
// 	// 	fmt.Println(err.Error())
// 	// }
// 	res, err := db.Exec(query, u.Username, u.Name, u.Email, u.Role, u.PasswordHash)
// 	if err != nil {
// 		fmt.Println("error: " + err.Error())
// 		return
// 	}
// 	e, _ := res.RowsAffected()
// 	i, _ := res.LastInsertId()
// 	fmt.Printf("Rows effected: %d\nLast inserted row: %d\n", e, i)
// 	// dis, err := json.Marshal(res)
// 	// fmt.Println("success :" + string(dis))
// }

// func RegisterUser(db *sql.DB, req user.CreateUserRequest, res *user.CreateUserResponse) error {
// 	// func hashPassword(password string) (string, error) {
// 	bytePassword := []byte(req.Password)
// 	byteHash, err := bcrypt.GenerateFromPassword(bytePassword, bcryptCost)
// 	req.Password = string(byteHash)
// 	if err != nil {
// 		return err
// 	}
// 	// return string(byteHash), err
// 	// }
// 	query := `INSERT INTO users(
// 				username,
// 				name,
// 				email,
// 				role,
// 				password_hash
// 				)
// 			VALUES($1, $2, $3, $4, $5)
// 			RETURNING
// 				id,
// 				username,
// 				name,
// 				email,
// 				role,
// 				created_at
// 				`
// 	return db.QueryRow(query, req.Username, req.Name, req.Email, req.Role, req.Password).Scan(&res.Id, &res.Username, &res.Name, &res.Email, &res.Role, &res.CreatedAt)
// }
