## V0.0.5 - Race List

### [Added]

- Created races, traits and race_traits tables with GORM models
- Created paginated race list endpoint
- Created race and traits response objects
- Created race and traits factories
- Added paginated races list view with debounced search
- Added races page link card to home page

### [Changed]

- Updated seeder format to run on a list of interfaces

### [Fixed]

- Fixed image positioning in frontend layout

## V0.0.4 - Class List

### [Added]

- Created classes table and GORM model
- Created paginated class list endpoint
- Created class and file response objects
- Created class and file factories
- Added seeded classes with logo and card background images
- Added classes route link card to home page
- Added classes list page with debounced search
- Added seeded races, traits and race card background images

## V0.0.3 - File Storage

### [Added]

- Added file storage interface with local implementation
- Added file storage to dependencies
- Created files table and model
- Created file handler with get endpoint to return files from storage
- Created mock file store for tests

### [Changed]

- Renamed services to dependencies
- Renamed go migrations package (go-migrations -> go_migrations) for consistency

## V0.0.2 - Authentication

### [Added]

- Added backend JWT middleware
- Created `users`, `roles` and `user_roles` tables in the database
- Created role and user repositories
- Created auth and user services
- Created auth request objects
- Created generic response wrapper
- Created auth, user and role response objects
- Created auth handler with register, login, refresh, me and logout endpoints
- Created test database in docker compose
- Created test helpers for sending http requests
- Created closer package
- Added helper methods to base test file
- Created mock auth service for tests
- Seeded role and user information into the database on startup
- Added @core library with vee-validate and feather icons
- Added current username to page header
- Added auth service and store module
- Added login and register views
- Added frontend route protection

### [Fixed]

- Fixed location of repositories package

## V0.0.1 - Project Initialisation

### [Added]

- Created changelog
- Added gitignore and dockerignore
- Added example env file
- Initialised Vue2 frontend with babel, eslint, tailwindcss, VueX store and Vue Router
- Added home page and 404 error page with basic route protection
- Created a server logging package
- Created echo validation package
- Created middleware logging package
- Created GitHub CI Actions workflow
- Created go migrations package
- Initialised tests directory
- Created docker compose stack structure
- Initialised GORM DB interface
- Created echo server with router
- Created GitHub PR template

> - **[Added]** — New features, files, endpoints, components, or dependencies introduced in this version
> - **[Changed]** — Modifications to existing behaviour, UI, configuration, or structure that are not bug fixes
> - **[Fixed]** — Bug fixes and corrections to unintended behaviour
> - **[Removed]** — Features, files, endpoints, or dependencies that have been deleted