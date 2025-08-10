package logger

import (
    "net/http"
    "time"

    "github.com/sirupsen/logrus"
)

func InitLogger() {
    log := logrus.StandardLogger()
    log.SetFormatter(&logrus.TextFormatter{
        FullTimestamp: true,
    })
}

func LoggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        log := logrus.StandardLogger()
        log.WithFields(logrus.Fields{
            "method": r.Method,
            "path":   r.URL.Path,
            "remote": r.RemoteAddr,
        }).Info("request started")
        next.ServeHTTP(w, r)
        log.WithFields(logrus.Fields{
            "method": r.Method,
            "path":   r.URL.Path,
            "took":   time.Since(start).String(),
        }).Info("request completed")
    })
}
