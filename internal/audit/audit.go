package audit

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Logger struct{ coll *mongo.Collection }

func New(ctx context.Context, uri string) (*Logger, error) {
	cli, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}
	pctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := cli.Ping(pctx, nil); err != nil {
		log.Printf("AVISO: Mongo no responde (%v); la auditoría usará fallback", err)
	}
	return &Logger{coll: cli.Database("judicial").Collection("auditoria")}, nil
}

type Entry struct {
	UserID, CircuitID, Action, Entity, EntityID, IP string
	Detail                                          map[string]any
}

// Log nunca rompe la operación de negocio: si Mongo cae, se registra el fallo
// en el log del servidor y se sigue. Tradeoff documentado: en producción
// esto se resuelve con un outbox pattern (auditoría garantizada sin bloquear).
func (l *Logger) Log(ctx context.Context, e Entry) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	doc := bson.M{
		"ts": time.Now().UTC(), "user_id": e.UserID, "circuit_id": e.CircuitID,
		"action": e.Action, "entity": e.Entity, "entity_id": e.EntityID,
		"ip": e.IP, "detail": bson.M(e.Detail),
	}
	if _, err := l.coll.InsertOne(ctx, doc); err != nil {
		log.Printf("AUDIT FALLBACK: %v (entry=%+v)", err, e)
	}
}
