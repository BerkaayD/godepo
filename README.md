# godepo

Go 1.22 ve üzeriyle çalışan bu terminal uygulaması stokları listeler, JSON dosyasındaki siparişleri eşzamanlı işler ve günlük rapor oluşturur. Yalnızca Go standart kütüphanesini kullanır.

## Çalıştırma

Proje dizininde aşağıdaki komutu çalıştırın.

```sh
go run ./cmd/godepo
```

Windows sürümünde `data` klasörünü `godepo.exe` ile aynı dizinde tutun ve uygulamayı çift tıklayarak açın.

Menüde `1` ürünleri, `2` kategori bazında stok değerlerini, `3` düşük stoklu ürünleri gösterir. `4` siparişleri işler, `5` uygulamayı kapatır. Örnek veride 25 siparişin 15’i tamamlanır. Kalan 10 sipariş hata durumlarını sınamak için hazırlanmıştır.

## Ayarlar

| Ortam değişkeni | Varsayılan değer |
| --- | --- |
| `GODEPO_PRODUCTS_PATH` | `data/products.json` |
| `GODEPO_ORDERS_PATH` | `data/orders.json` |
| `GODEPO_OUTPUT_DIR` | `output` |
| `GODEPO_LOG_PATH` | Çıktı dizinindeki `orders.log` |
| `GODEPO_WORKERS` | 4 |
| `GODEPO_QUEUE_SIZE` | 8 |
| `GODEPO_TIMEOUT_MS` | 2000 ms |
| `GODEPO_LOW_STOCK_THRESHOLD` | 5 adet |

## Siparişler ve çıktılar

- Her oturumda sipariş dosyası bir kez işlenir. Ctrl+C yeni sipariş alımını durdurur ve devam eden siparişlerin sonuçlanmasını bekler.
- Ödemeler simüle edilir. Kredi kartı komisyonu %2, havale komisyonu %1’dir. Cüzdan komisyonsuzdur ve her müşteri oturuma 1.000 TL bakiyeyle başlar.
- Uygulama güncel stoğu `products.json`, günlük özeti `report.json` olarak çıktı dizinine yazar. Parasal tutarlar kuruş cinsindendir. İşlenen her sipariş için `orders.log` dosyasına zaman damgalı bir satır eklenir.

## Testler

```sh
go test ./...
go test -race ./...
go vet ./...
gofmt -l .
```


## Kaynaklar ve araçlar

- OpenAI Codex
- Resmi Go dokümantasyonu
- Codemag
- Go by Example
