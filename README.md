# godepo — Eşzamanlı Sipariş İşleme Sistemi

CENG434 dersi için geliştirilen **godepo**, ürün ve sipariş verilerini JSON dosyalarından okuyan bir terminal uygulamasıdır. Siparişleri eşzamanlı işler, stokları günceller ve günlük satış raporu oluşturur. Proje Go 1.22 veya üzeriyle çalışır ve yalnızca Go standart kütüphanesini kullanır.

## Çalıştırma

Uygulamayı başlatmak için `go.mod` dosyasının bulunduğu dizinde şu komutu çalıştırın.

```sh
go run ./cmd/godepo
```

Menüde `1` tüm ürünleri, `2` kategori bazında stok değerlerini, `3` düşük stoklu ürünleri gösterir. `4` siparişleri işler, `5` uygulamayı kapatır.

## Örnek çalışma

[12 ürün](data/products.json) ve [25 sipariş](data/orders.json) ile stok değişimini görmek için sırasıyla **2 → 4 → 2 → 5** seçeneklerini kullanın.

| Varsayılan ayarlarla beklenen sonuç | Değer |
| --- | ---: |
| Başlangıç stok değeri | 20.407,60 TL |
| Tamamlanan sipariş | 15 |
| Başarısız sipariş | 10 |
| Zaman aşımına uğrayan sipariş | 0 |
| Brüt ciro | 10.798,45 TL |
| Kalan stok değeri | 9.609,15 TL |

Son 10 sipariş, hata durumlarını sınamak için hazırlandı. Örneğin, sipariş başına sınır **10 farklı üründür**. `S11` siparişinde `P08` iki kez geçer. Bu yüzden 11 satırdaki 10 farklı ürün kabul edilir. `S21` ise 11 farklı ürün içerdiği için reddedilir.

## Sipariş işleme akışı

1. [Worker havuzundaki](internal/processing/pool.go) goroutine’ler tamponlu kanaldan sipariş alır. Sipariş için tanınan süre, worker siparişi aldığında başlar.
2. [Sipariş işleyicisi](internal/processing/processor.go) kalemleri doğrular ve aynı ürüne ait adetleri toplar. [Stok yönetimi](internal/inventory/reserve.go) tüm ürünlerin stoklarını tek kilit altında kontrol eder ve yeterli stok varsa siparişin tamamını ayırır.
3. [Ödeme yöntemleri](internal/payment/payment.go) ortak `Payer` arayüzünü kullanır ve komisyon hesabını struct gömme yoluyla paylaşır. Ödemeler yerel olarak simüle edilir. Kredi kartında %2, havalede %1 komisyon uygulanır. Cüzdan komisyonsuzdur ve her müşterinin başlangıç bakiyesi 1.000 TL’dir.
4. Ödeme reddedilirse, süre dolarsa veya sipariş işlenirken panik oluşursa ayrılan stok geri verilir. Diğer siparişler işlenmeye devam eder. **Ctrl+C** yeni iş alımını durdurur ve başlamış siparişlerin tamamlanmasını bekler.

## Girdi ve çıktılar

Uygulama her oturumda sipariş grubunu bir kez işler. Girdi dosyalarını korur ve sonuçları varsayılan olarak `output/` dizinine yazar. JSON dosyalarındaki parasal tutarlar kuruş cinsindendir.

| Dosya | İçerik |
| --- | --- |
| `products.json` | İşlem sonrası güncel stoklar |
| `report.json` | Sipariş durumları, kategori ciroları, komisyon ve hata nedenleri |
| `orders.log` | İşlenen her sipariş için zaman damgalı bir satır. Önceki kayıtlar korunur. |

## Ortam değişkenleri

| Değişken | Varsayılan değer |
| --- | --- |
| `GODEPO_PRODUCTS_PATH` | `data/products.json` |
| `GODEPO_ORDERS_PATH` | `data/orders.json` |
| `GODEPO_OUTPUT_DIR` | `output` |
| `GODEPO_LOG_PATH` | Çıktı dizinindeki `orders.log` |
| `GODEPO_WORKERS` | 4 |
| `GODEPO_QUEUE_SIZE` | 8 |
| `GODEPO_TIMEOUT_MS` | 2000 ms |
| `GODEPO_LOW_STOCK_THRESHOLD` | 5 adet |

## Testler

```sh
go test ./...
go test -race ./...
go vet ./...
gofmt -l .
```

Veri yarışı denetimini örnek siparişlerle denemek için `go run -race ./cmd/godepo` komutunu çalıştırıp menüden `4` seçin. 20 işlevsel gereksinimin her birini ilgili test ve gözlenen sonuçla eşleştirir.

## Kaynaklar ve araçlar


- [Resmî Go dokümantasyonu] (https://go.dev/doc/)
- [Go by Example] (https://gobyexample.com/)
- Codemag
- OpenAI Codex
