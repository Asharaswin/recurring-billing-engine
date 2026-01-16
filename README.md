# Recurring Billing Engine

> A cycle-based recurring billing engine designed for subscription systems with flexible invoicing and multi-cycle payment support.

This project focuses on **core billing domain logic**, separating subscription lifecycle, billing cycles, and invoice generation — without coupling to payment gateways.

---

## ✨ Key Features

- Subscription-based billing
- Cycle-driven billing model
- Multi-cycle invoices (pay multiple periods in one invoice)
- Decoupled invoice system (invoice is not tied to a single subscription)
- Soft delete support
- Feature Driven Development (FDD) structure
- Designed for extensibility & real-world billing cases

---

## 🧠 Domain Overview

This engine models recurring billing using **explicit billing cycles**, enabling flexible invoice creation and payment flows.

### Core Relationships

```
Subscription
   └── SubscriptionCycle (period-based)
            └── InvoiceItem
                     └── Invoice
```

### Why This Design?

- Subscription data is mutable (plan, price, status can change)
- Billing cycles are immutable (represent historical billing periods)
- Invoices are payment containers, not subscription-bound
- One invoice can pay multiple cycles (and multiple subscriptions in future extensions)

This avoids common billing pitfalls where historical invoices change due to subscription updates.

---

## 🧩 Main Entities

| Entity | Responsibility |
|------|---------------|
| Subscription | Active customer subscription |
| SubscriptionCycle | Represents a fixed billing period |
| Invoice | Payment container |
| InvoiceItem | Line item linking invoice to cycle |
| Plan / PlanPrice | Subscription pricing models |
| User / Role / Permission | Access & ownership |

---

## 🔁 Typical Billing Flow

1. Create a **Subscription**
2. Generate **Subscription Cycles** (via cron or job)
3. Build **Invoice** from one or more cycles
4. Mark invoice as **paid**
5. Preserve historical billing data

---

## 📁 Project Structure (FDD)

```
├── config
├── database
├── features
│   ├── subscription
│   ├── billing
│   ├── invoice
│   └── auth
├── models
├── routes
├── helpers
└── main.go
```

Each feature owns:
- controller
- service
- contract
- repository (if needed)

This keeps business logic isolated and scalable.

---

## 🚧 Project Status

> ⚠️ Work in Progress

This repository is focused on:
- Domain modeling
- Billing correctness
- Architecture clarity

Not yet included:
- Payment gateway integration
- UI / frontend
- Production-ready deployment

---

## 🧪 Planned Improvements

- Unit tests for billing cycles & invoice aggregation
- API usage examples
- Architecture diagram
- Event-based billing hooks

---

## 🛠 Tech Stack

- Go
- GORM
- UUID
- Feature Driven Development (FDD)

---

## 📄 License

This project is licensed under the **MIT License**.

---

## 👤 Author

**Ashar Aswin**  
Backend Engineer — Go / System Design  
GitHub: https://github.com/Asharaswin
