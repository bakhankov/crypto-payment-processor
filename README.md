# Crypto Payment Processor
Simple yet fully functional crypto payment processor implementation.

## How it works
### User perspective
Note: We assume the direct client of the payment processor is another backend service, not a user.

1. The client service initiates a payment by sending a request to the API with the necessary payment details.
2. Response contains the order ID and address which the user must send the payment to.
3. After user sends the payment, the payment processor will confirm the payment and update the order status.
4. Webhook then notifies the client service about the payment status.
5. The client service can then retrieve the payment status by order ID, ensuring the payment is complete.

### Under the hood

1. On order creation request processor will check the request validity (e.g. required fields are present, blockchain is supported).
2. If the request is valid, new address-key pair will be generated and stored in the database.
3. The order will be created in the database with a status of "pending".
4. The payment processor will then check time to time for the address balance and confirm the payment (implementation of payment confirmation may vary).
5. Once the payment is confirmed, the order status will be updated to "paid" and the webhook will be triggered (if configured).
6. The processor then initiates the withdrawal process for the received funds to specified wallet address (if configured).

## Service structure

1. **Processor**
2. **API** (can have multiple implementations: REST, GraphQL, gRPC, WebSocket)
3. **Storage** (can have multiple implementations: SQL, NoSQL)
4. **Blockchain** (can have multiple implementations: Ethereum, Solana, Bitcoin, Tron)
5. **Webhook** (can be deactivated)
6. **Withdrawal** (can be deactivated)

![C4 Diagram: Components](./docs/C4-3-Components.png "Service structure")


## Definitions
`blockchain` - Concrete chain with unique chain_id (e.g. ethereum, sepolia, bsc, polygon)

`blockchain_type` - Type of blockchain (e.g. ethereum for Ethereum/BSC/Polygon)

## Environment variables
`DATABASE_URL` - Postgres connection string (e.g. `postgres://user:password@localhost:5432/dbname`)

`WEBHOOK_URL` - URL for the webhook endpoint (e.g. `http://localhost:8000/api/payment_webhook`)

`PRIVATE_KEY_ENCRYPTION_SECRET` - Secret for encrypting private keys (must be 16, 24, or 32 bytes long)

`GAS_TANK_PRIVATE_KEY_PER_CHAIN` - Private keys for gas tank per chain in the format `chain_id:private_key`, multiple entries separated by commas (e.g. `ethereum-sepolia:<private_key>,polygon-pos:<private_key>,bsc:<private_key>,ethereum-mainnet:<private_key>`)

`HTTP_API_URL` - URL for the HTTP API server (e.g. `localhost:8080`)

`WITHDRAWAL_SCAN_INTERVAL` - Interval for scanning withdrawals (e.g. `90s`) 

`WEBHOOK_SCAN_INTERVAL` - Interval for scanning webhooks (e.g. `90s`)

`ORDER_EXPIRATION` - Duration for order expiration (e.g. `1h`)

`API_SIGNATURE_KEY` - Key for API request signing (e.g. `my_api_signature_key`)

`WEBHOOK_SIGNATURE_KEY` - Key for webhook request signing (e.g. `my_webhook_signature_key`)

## Getting Started
### Initiate the database
```bash
DB_NAME=<db_name>
DB_USER=<username>
psql -c "CREATE ROLE $DB_USER WITH LOGIN PASSWORD '<password>';"
psql -c "CREATE DATABASE $DB_NAME OWNER $DB_USER;"
psql -U postgres -d $DB_NAME -f create-tables.sql -v user=$DB_USER
```
### Configure chains
1. Copy `chains-example.yaml` to `chains.yaml`
2. Edit `chains.yaml` to add your own RPC URLs and withdrawal recipient addresses
### Set environment variables
1. Copy `.env.example` to `.env` or set environment variables in your own way
2. Edit `.env` to set your own values