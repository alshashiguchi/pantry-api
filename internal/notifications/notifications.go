package notifications

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Roda em background verificando itens próximos do vencimento.
// Em produção usaria: AWS Lambda, K8s CronJob, Temporal ou Asynq.
// Aqui usamos goroutine + ticker pra aprendizado.
type ExpiryChecker struct {
	db          *pgxpool.Pool
	warningDays int
	ticker      *time.Ticker
	done        chan bool
}

func NewExpiryChecker(db *pgxpool.Pool, warningDays int) *ExpiryChecker {
	return &ExpiryChecker{db: db, warningDays: warningDays, done: make(chan bool)}
}

func (ec *ExpiryChecker) Start() {
	ec.ticker = time.NewTicker(1 * time.Hour)
	go func() {
		ec.check() // executa imediatamente na primeira vez
		for {
			select {
			case <-ec.ticker.C:
				ec.check()
			case <-ec.done:
				ec.ticker.Stop()
				log.Println("🔔 Serviço de notificação parado")
				return
			}
		}
	}()
	log.Printf("🔔 Notificação ativa (a cada 1h, alerta %d dias antes)", ec.warningDays)
}

func (ec *ExpiryChecker) Stop() { ec.done <- true }

func (ec *ExpiryChecker) check() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	rows, err := ec.db.Query(ctx,
		`SELECT pi.name, pi.expires_at, pi.quantity, pi.unit, u.name, u.email
		 FROM pantry_items pi JOIN users u ON pi.user_id = u.id
		 WHERE pi.expires_at BETWEEN NOW() AND NOW() + $1 * INTERVAL '1 day'
		 ORDER BY pi.expires_at ASC`, ec.warningDays)
	if err != nil {
		log.Printf("❌ Erro ao verificar vencimentos: %v", err)
		return
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var itemName, userName, userEmail, unit string
		var expiresAt time.Time
		var quantity int

		if err := rows.Scan(&itemName, &expiresAt, &quantity, &unit, &userName, &userEmail); err != nil {
			continue
		}
		daysLeft := int(time.Until(expiresAt).Hours() / 24)

		// Aqui você integraria com serviço real:
		// - Email: SendGrid, SES, SMTP
		// - Push: Firebase
		// - Telegram/Discord bot
		// - SMS: Twilio
		log.Printf("📢 ALERTA %s (%s): %s (%d %s) vence em %d dia(s)",
			userName, userEmail, itemName, quantity, unit, daysLeft)
		count++
	}

	if count > 0 {
		log.Printf("🔔 %d item(s) próximo(s) do vencimento", count)
	}
}
