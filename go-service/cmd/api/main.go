package main

import (
	"fmt"
	"go-service/internal/adapters/ccxt"
	"go-service/internal/adapters/handlers"
	"go-service/internal/core/service"
	"log"
	"os"

	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("🚀 Go Trading Servisi Başlatılıyor...")
	err := godotenv.Load()
	if err != nil {
		log.Println(".env dosyası okunamadı")
	}

	apiKey := os.Getenv("BYBIT_TESTNET_API_KEY")
	secretKey := os.Getenv("BYBIT_TESTNET_SECRET_KEY")

	if apiKey == "" || secretKey == "" {
		log.Fatal("[-] Hata: API key veya Secret key bulunamadı. ")
	}
	// =====================================================================
	// 1. DEPENDENCY INJECTION (BAĞIMLILIK ENJEKSİYONU) BÖLÜMÜ
	// Hexagonal mimaride tüm parçalar burada, içten dışa doğru birleştirilir.
	// =====================================================================

	// A. API Anahtarları (Testnet için olanları buraya giriyorsun)
	// NOT: Şimdilik buraya elle yazıyoruz ama projeyi canlıya (prod) alırken
	// bunları .env dosyasından (os.Getenv) okumamız gerekecek. Güvenlik şart!

	// B. DRIVEN ADAPTER (Çıkış Kapısı): CCXT Bybit Adaptörünü ayağa kaldırıyoruz.
	// Bu bizim dış dünyadaki borsaya dokunan "iğnemiz".
	bybitAdapter := ccxt.NewBybitAdapter(apiKey, secretKey)

	// C. CORE SERVICE (Sistemin Beyni): İş mantığımızı başlatıyoruz.
	// Oluşturduğumuz borsa iğnesini (bybitAdapter), servisin kalbine enjekte ediyoruz.
	orderService := service.NewOrderService(bybitAdapter)

	// D. DRIVING ADAPTER (Giriş Kapısı): HTTP Handler'ı ayağa kaldırıyoruz.
	// İşlem yapma yetkisi olan servisimizi, kapıdaki memurun (Handler) eline veriyoruz.
	signalHandler := handlers.NewSignalHandler(orderService)

	// =====================================================================
	// 2. HTTP SUNUCUSU (FIBER) KURULUMU
	// =====================================================================

	// Yeni bir Fiber v3 uygulaması oluşturuyoruz
	app := fiber.New()

	// =====================================================================
	// 3. ROTALAR (ENDPOINTS)
	// =====================================================================

	// Sistemin ayakta olup olmadığını tarayıcıdan test etmek için küçük bir Ping rotası
	app.Get("/ping", func(c fiber.Ctx) error {
		return c.SendString("pong 🏓 Sistem tıkır tıkır çalışıyor şef!")
	})

	// ASIL ROTA: Python botundan (Passivbot) gelecek POST isteklerini karşılayacak kapı.
	// Gelen istek doğrudan SignalHandler içindeki HandleSignal metoduna düşer.
	app.Post("/api/order", signalHandler.HandleSignal)

	// =====================================================================
	// 4. MOTORLARI ÇALIŞTIR
	// =====================================================================

	fmt.Println("✅ Tüm kablolar bağlandı. Hexagonal mimari hazır!")
	fmt.Println("🌐 Sunucu http://127.0.0.1:3000 adresinde dinlemede...")

	// Sunucuyu 3000 portunda başlat. Eğer başlatılırken bir hata olursa uygulamayı durdur (log.Fatal)
	err = app.Listen(":3000")
	if err != nil {
		log.Fatalf("[-] Sunucu başlatılamadı: %v", err)
	}
}
