

# BGMP Project Documentation

## Project Overview
BGMP (Blood Glucose Management Platform) is a blood glucose management platform developed using the Go programming language. It aims to provide users with comprehensive blood glucose monitoring, data analysis, and health advisory services. The project is built with the Gin framework, uses GORM for database operations, and employs JWT for user authentication.

## Functional Modules
- **User Management**: Supports user registration, login, profile updates, and maintenance of health records.
- **Blood Glucose Monitoring**: Records and analyzes user blood glucose data, supporting historical data queries and trend analysis.
- **Diet Management**: Tracks user eating habits, providing nutritional analysis and personalized recommendations.
- **Exercise Management**: Records user exercise activities, calculates calories burned, and provides health guidance.
- **Doctor Collaboration**: Allows doctors to view patient data and develop personalized treatment plans.
- **File Management**: Supports uploading, downloading, and deleting relevant medical files.

## Technology Stack
- **Backend**: Go Language + Gin Framework
- **Database**: MySQL + GORM
- **Authentication**: JWT
- **Deployment**: Docker

## Installation and Deployment
1. **Clone the Repository**:
   ```bash
   git clone https://gitee.com/ericwvi/bgmp.git
   cd bgmp
   ```

2. **Build the Image**:
   ```bash
   docker build -t bgmp .
   ```

3. **Run the Container**:
   ```bash
   docker run -d -p 36592:36592 --name bgmp bgmp
   ```

## Usage Instructions
- **API Documentation**: The project provides detailed RESTful API documentation covering functional modules such as user management, blood glucose monitoring, and diet management.
- **Configuration Files**: `config.prod.yaml` is used for production environment configuration, and `config.dev.yaml` for development environment configuration.

## Contribution Guidelines
Code contributions are welcome! Please follow these steps:
1. Fork the repository
2. Create a new branch (`git checkout -b feature/new-feature`)
3. Commit your changes (`git commit -am 'Add new feature'`)
4. Push the branch (`git push origin feature/new-feature`)
5. Create a Pull Request

## License
This project uses the MIT License. For details, please refer to the `LICENSE` file.

## Contact Information
For any questions or suggestions, please contact the project maintainer.