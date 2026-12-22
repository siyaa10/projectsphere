# ProjectSphere – API Testing with Postman

## 1. Overview

This folder contains the Postman API test collection developed for the ProjectSphere application.

The collection is designed to verify the functionality, reliability and security of the application's REST APIs through practical API testing.

A total of **15 essential API requests** are included, covering authentication, organization management, employee management, project management, task operations, collaboration and dashboard functionality.

## 2. Tools and Technologies

- Postman
- REST API
- JSON
- HTTP methods (GET, POST, PUT, PATCH, DELETE)
- JWT Authentication
- Bearer Token Authorization

## 3. Collection Structure

The collection is organised into the following modules:

| Module | Testing Coverage |
|---|---|
| Health | Backend health check |
| Authentication | Successful login and invalid credential handling |
| Organizations | Organization listing and registration |
| Users & Employees | Employee creation and management |
| Projects | Project creation and retrieval |
| Tasks | Task creation and status updates |
| Comments | Task collaboration |
| Security | Role-based access and privilege escalation prevention |
| Dashboards | Super Admin dashboard API |

**Total API requests: 15**

## 4. Environment Configuration

The `ProjectSphere_Local.postman_environment.json` file contains the environment variables required to execute the collection.

The main variables include:

- `base_url` – Base URL of the backend API.
- Login credentials for the required user roles.
- JWT access tokens for authenticated requests.
- Organization, employee, project and task identifiers.

### Base URL

For the Docker-based local environment:

`http://localhost:8081/api`

Select **ProjectSphere Local** from the Postman environment dropdown before executing requests.

Ensure that the backend service is running and the required environment variables are configured.

## 5. Authentication and Authorization

The application uses JWT-based authentication.

The login requests obtain access tokens, which are used for subsequent authenticated API calls through Bearer Token authorization.

The collection also includes negative authentication and authorization scenarios to verify that invalid credentials and unauthorised privilege escalation attempts are properly rejected.

## 6. Test Execution

The API requests are organised by module to support structured execution.

Recommended execution order:

1. Health Check
2. Authentication
3. Organization Management
4. Employee Management
5. Project Management
6. Task Management
7. Task Comments
8. Dashboard

Some requests depend on previously generated identifiers and authentication tokens. Execute the prerequisite requests before their dependent operations.

## 7. Expected Results

The API responses are verified using HTTP status codes and response data.

| Scenario | Expected HTTP Status |
|---|---:|
| Successful health check | 200 OK |
| Successful login | 200 OK |
| Invalid login credentials | 401 Unauthorized |
| Successful organization creation | 201 Created |
| Successful employee creation | 201 Created |
| Successful project creation | 201 Created |
| Successful task creation | 201 Created |
| Successful task status update | 200 OK |
| Successful task comment creation | 201 Created |
| Blocked privilege escalation | 403 Forbidden |

The expected status codes are used as test assertions; actual execution results are documented through the test evidence.

## 8. Test Evidence

Screenshots of selected Postman API executions are maintained in the project's `screenshots(evidence)` folder.

The evidence demonstrates successful API operations, authentication handling, negative testing and security validation.

## 9. Files Included

- `ProjectSphere_API_Tests_Final_15.postman_collection.json` – Postman collection containing 15 API requests.
- `ProjectSphere_Local.postman_environment.json` – Environment configuration for local API testing.
- `README_Final_Postman_15.md` – API testing documentation.

## 10. Conclusion

The Postman API testing collection provides practical validation of the ProjectSphere backend APIs across its major functional modules.

It demonstrates API functionality, JWT-based authentication, role-based authorization, request validation and application-level error handling.