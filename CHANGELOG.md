# Requirements / Change Log


Changelog 0.1
- Initialized Go module with baseline server entrypoint.
- Added dependencies: gin, JWT, bcrypt, godotenv, gorm (postgres driver), CompileDaemon tool pin.


Changelog 0.2
- Verified build succeeds via `go build ./...`.
- Implemented database connection using Gorm with Supabase PostgreSQL.
- Added `ConnectToDB()` function in `initializers/connectToDB.go` with global DB instance.
- Configured DATABASE_URL environment variable for Supabase connection.


Changelog 0.3
- Enhanced database connection error handling with detailed logging.
- Created User model with email and password fields.
- Implemented signup endpoint (POST /signup) with password hashing using bcrypt.
- Added `controllers/usersController.go` with Signup function.


Changelog 0.4 
-  http://localhost:3000/signup  ```
{
  "email":"hellorabbit@gmail.com",
  "password":"hellorabbit121"
} ```


Changelog 0.5
- Added UUID 
- Added Middleware
- Data flow 
  - Login -> Validate user(Middleware) -> get user id -> show profile ,
  - RequireOwnership ensures the authenticated user can only access their own profile

- Modified user model 


