# api-request-collection Specification

## Purpose
Let a person explore and validate a DataSnoop server with ready-made requests that always match the interfaces the server offers.

## Requirements

### Requirement: Coverage of every external interface
The repository SHALL provide a request collection that covers every HTTP route, every GraphQL query field with its arguments and result fields, and every gRPC method that the server exposes.

#### Scenario: Interface added without a request
- **WHEN** the server gains a route, a query field, an argument, a result field, or a gRPC method that no request uses
- **THEN** the repository checks fail and name what is missing

#### Scenario: Request for something removed
- **WHEN** a request uses a route, field, argument, method, or message field that the server no longer offers
- **THEN** the repository checks fail and name the request

### Requirement: Requests work against a local server
The collection SHALL run against a locally started server using only the values it ships with, except where the client requires the user to select the gRPC definitions.

#### Scenario: Investigation journey
- **WHEN** a user sends the ingestion requests and then the queries, without editing them
- **THEN** the queries return the endpoint, the failed operation, its log, and its host measurements

#### Scenario: Rejected credentials
- **WHEN** a user sends a request that is documented as missing or carrying a wrong token
- **THEN** the server refuses it

### Requirement: No real credentials in the collection
The collection MUST contain only the local development token values, and MUST let the user replace server addresses and tokens in one place.

#### Scenario: Another installation
- **WHEN** a user changes the address and token values
- **THEN** every request uses them without further edits
