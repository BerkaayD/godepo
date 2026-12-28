# godepo doğrulama raporu

Windows x64 ve Go 1.27.0 üzerinde 20 işlevsel gereksinimin aşağıdaki kontrolleri geçti. Ödeme işlemleri yerel simülasyondur. Deneme sürümünde öğrenci bilgileri bulunmaz.

## Örnek çalışma

[Örnek siparişler](../data/orders.json) varsayılan ayarlarla işlenince 25 siparişten 15’i tamamlandı, 10’u beklenen nedenlerle reddedildi. Zaman aşımı ve başlanmamış sipariş sayısı sıfırdı. Toplam komisyon 130,42 TL oldu.

| Kategori | Başlangıç stok değeri | Brüt ciro | Kalan stok değeri |
| --- | ---: | ---: | ---: |
| Elektronik | 9.243,60 TL | 5.995,70 TL | 3.247,90 TL |
| Gıda | 4.327,50 TL | 1.702,50 TL | 2.625,00 TL |
| Kırtasiye | 1.539,50 TL | 352,25 TL | 1.187,25 TL |
| Spor | 5.297,00 TL | 2.748,00 TL | 2.549,00 TL |
| **Toplam** | **20.407,60 TL** | **10.798,45 TL** | **9.609,15 TL** |

## Gereksinim ve kanıt

| Madde | Kontrol | Sonuç |
| --- | --- | --- |
| FR-1 | `TestLoadProducts` ve `TestProductMenu` | 12 örnek ürün yüklendi. Sıfır stok ve eksik alan ayrıştırıldı. |
| FR-2 | `TestProductQueries` | Sıralama kategoriyi, adı ve eşitlik halinde kimliği izledi. |
| FR-3 | `TestProductMenu` | Dört kategori ve genel stok değeri yukarıdaki tutarlarla eşleşti. |
| FR-4 | `TestProductQueries` | Eşik 5 iken 0 ve 4 dahil, 5 ve 6 hariç tutuldu. |
| FR-5 | `TestOrderRows` ve `TestOrderMenuAndFiles` | Sipariş kimliği, müşteri, yöntem ve kalemler okundu. Tek bozuk kayıt diğerlerini engellemedi. |
| FR-6 | S16–S20, `TestRejectBeforePayment` | Boş sepet, sıfır veya negatif adet, bilinmeyen ürün ve yöntem reddedildi. |
| FR-7 | S10, S11 ve S21 | 10 farklı ürün kabul edildi. 11 satırda 10 ürün kabul edildi. 11 farklı ürün reddedildi. |
| FR-8 | [Yöntem kaydı](../cmd/godepo/main.go) ve `TestRollbackAndWorkerSurvival` | Üç ödeme yöntemi ve ayrı bir test tipi aynı `Payer` arayüzüyle çalıştı. |
| FR-9 | [Ödeme kodu](../internal/payment/payment.go) ve `TestCommission` | Üç tipte `terms` gömülü. Kart ve havale komisyonları kuruş düzeyinde doğrulandı. |
| FR-10 | `TestConcurrentWallet` ve S24 | 100 TL bakiyede iki eşzamanlı 75 TL ödemeden biri geçti. 25 TL kaldı. |
| FR-11 | `TestLastUnit`, `TestInterruptDrainsActiveOnly` | 16 worker, 1 siparişlik kuyruk ve 100 siparişle tek stok için bir satış ve 99 ret oluştu. Her sipariş bir kez sonuçlandı. |
| FR-12 | `TestRejectBeforePayment`, `TestRollbackAndWorkerSurvival` | Kısmi stok eksikliğinde tahsilat denenmedi. Ödemeden önce iki kalem de ayrıldı. Ret halinde ikisi de geri verildi. |
| FR-13 | `TestTimeoutReportAndAppend` ve `TestWalletTimeout` | 1 ms sınırda 16 zaman aşımı, 9 doğrulama veya stok hatası görüldü. Stok, bakiye ve ciro değişmedi. |
| FR-14 | `TestInterruptDrainsActiveOnly` ve ayrı Windows konsolunda Ctrl+C | 1 worker ile ilk kayıt yazıldıktan sonra kesme sinyali verildi. Başlamış ikinci sipariş tamamlandı, 23 sipariş başlamadı. İki log satırı, güncel stok ve rapor yazıldı. Çıkış kodu 0 oldu. |
| FR-15 | `TestRollbackAndWorkerSurvival/panic` | Ödeme sırasında oluşturulan panik tek siparişi etkiledi. Aynı worker sonraki siparişi tamamladı. |
| FR-16 | `TestDefaults`, `TestCustomSettings` ve `TestInvalidSettings` | Varsayılanlar, özel yollar, sayı sınırları ve geçersiz değerler sınandı. |
| FR-17 | `TestOrderMenuAndFiles` | Yeni dizinde iki JSON oluşturuldu. 12 son stok miktarı, hata nedenleri, sipariş durumları ve ciro geri okunarak doğrulandı. |
| FR-18 | `TestOrderMenuAndFiles`, `TestTimeoutReportAndAppend` | Tek çalışmada 25 benzersiz zaman damgalı kayıt, iki çalışmada 50 satır görüldü. |
| FR-19 | `TestProductMenu` ve `TestOrderMenuAndFiles` | Beş seçim, geçersiz giriş, güncel stok görüntüsü ve tekrar işleme koruması çalıştı. |
| FR-20 | `TestStartupErrors`, `TestProductFileErrors` ve `TestBatchErrorsReturnToMenu` | Girdi, ayar ve dosya hataları bildirildi. Sipariş dosyası ve çıktı yolu hatalarından sonra menü kullanılabildi. |

## Teknik kontroller

- `gofmt -l .` çıktı vermedi. `go vet ./...` ve `go test ./...` geçti.
- `go test -race ./...` ve `go run -race ./cmd/godepo` çalışırken veri yarışı raporlanmadı. Ödeme ve eşzamanlılık testleri ayrıca 12 kez tekrarlandı.
- `go list -m all` yalnızca `godepo` modülünü listeledi. Kodda array, slice, map, struct, arayüzler, gömme, goroutine, tamponlu kanal, `select`, `defer` ve siparişe özel `recover` kullanıldı.
- Deneme arşivinin adı kişisel bilgi içermez. Teslim adı, bireysel çalışma koşulu ve dersin kaynak kullanım kuralları teslimden önce ayrıca değerlendirilmelidir. Kullanılan destek [README](../README.md) içinde açıklanır.
