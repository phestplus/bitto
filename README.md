Bitto Bank – Core Banking API

Bitto Bank is a simulated, production-grade Core Banking System built in Go for educational, testing, and demonstration purposes. It is designed to mimic the structure, architecture, and functionalities of a real-world banking system, but it is not a real bank and should never be used for actual financial transactions.


---

⚙️ Overview

Bitto Bank provides a robust backend framework for simulating banking operations such as account management, transfers, and ledgers. It is ideal for learning, prototyping, and testing core banking concepts in a safe environment.

Key features include:

Modular, maintainable clean architecture

Structured logging and observability using Zap

Centralized error handling and validation

ACID-compliant transfer and transaction system

Double-entry ledger for accurate financial simulations

Environment-based configuration for easy deployment



---

🏗 Architecture

The system is designed with production-ready principles in mind:

1. Modular Clean Architecture – Separate layers for handlers, services, repositories, and models for scalability and testability.


2. Structured Logging – Use Zap Logger to capture detailed operational logs.


3. Error Handling – Centralized error responses with proper HTTP status codes and logging.


4. Transactions & ACID Compliance – Simulated banking transfers ensure atomicity, consistency, isolation, and durability.


5. Double-Entry Ledger – Every transaction affects two accounts for accurate simulation of debit and credit flows.


6. Environment Configuration – Easily switch between development, staging, and production-like environments using .env files.




---

💻 Tech Stack

Go – Backend language for performance and simplicity

Gin – HTTP web framework

GORM – ORM for PostgreSQL

PostgreSQL – Relational database for accounts and transactions

Zap Logger – Structured logging



---

🚧 Project Status

Phase 1 – Project Initialization

Project structure defined

Core modules created: Accounts, Transactions, Ledger

Basic CRUD endpoints implemented

Centralized logging and error handling setup

Environment configuration implemented


> Note: This is a simulated project intended for learning and testing only. It does not process real financial data.




---

🔒 Disclaimer

This project is entirely fictional. Bitto Bank is not a licensed financial institution. All account balances, transactions, and operations are simulated. Do not use this system for real money or financial operations.