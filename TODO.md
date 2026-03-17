# SPRINT 4 — AUTOMAÇÃO DE OPERAÇÃO (WhatsApp + Order Logs)



- [ ] 2. Complete truncated files: handlers/auth.go, models/lead.go, utils/password.go
- [ ] 3. Create database/schema.sql (users, products, orders, order_logs)
- [ ] 4. Update backend/cmd/server/main.go (DB conn, middleware, register handlers)

## Core Features
- [ ] 5. Create backend/internal/models/order.go (Order + OrderLog)
- [ ] 6. Create backend/internal/services/whatsapp.go

- [ ] 8. Register /api/orders + /api/admin/orders/* in main.go (JWT protect admin)

## Frontend Integration

- [ ] 10. Update lia-loca-web/api/lead.js (optional: create pending order)
- [ ] 11. Minor JS in lia-loca.html (use backend endpoints)

## Testing & Deploy
- [x] 12. docker
- [ ] 13. vercel dev (full flow: builder → checkout → WA auto-open)

Next: Run `go mod tidy` in backend/ after deps.
