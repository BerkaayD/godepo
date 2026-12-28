# godepo — Eşzamanlı sipariş işleme sistemi

Bu plan CENG434 ödevindeki 20 işlevsel gereksinimi ve teslim kurallarını kapsar. Kaynak, `godepo.docx` içindeki “Fonksiyonel Gereksinimler” ve “Kurallar” bölümleridir.

**Uygulama durumu.** Beş menü seçeneği, sipariş işleme, ödeme simülasyonları ve dosya çıktıları çalışır durumda. Bu belge başlangıçtaki tasarım planını korur. Uygulanan tercihler [README](../README.md), sonuçlar [doğrulama raporu](test-raporu.md) içinde yer alır.

Kullanıcı terminalden ürünleri ve stok değerlerini inceleyecek, siparişleri toplu işletecek ve çalışmanın sonunda güncel stok ile günlük raporu alacak. Uygulama yalnızca Go standart kütüphanesini kullanacak.

**Tasarımın merkezindeki kural** her siparişin stok, ödeme, log ve raporda tutarlı bir sonuca sahip olmasıdır. Örneğin elde tek ürün varsa iki eşzamanlı siparişten en fazla biri onu satın alabilir. Ödemesi reddedilen sipariş stok veya ciro üzerinde kalıcı bir değişiklik bırakamaz.

## 1. Gereksinimler ve kabul kontrolleri

İkinci sütun belgedeki yükümlülüğü, son sütun ise bunu sınamak için önerilen kontrolü gösterir. Belgenin açık bıraktığı davranışlar 4. bölümde ayrıca belirtilmiştir.

### Ürünler ve siparişler

| Madde | Beklenen davranış | Nasıl doğrularız? |
| --- | --- | --- |
| FR-1 | Açılışta JSON dosyasından ürün ID’si, ad, kategori, fiyat ve stok yüklenir. | Örnek dosyadaki tüm alanları bellekteki karşılıklarıyla karşılaştırırız. |
| FR-2 | Tüm ürünler önce kategoriye, aynı kategoride ada göre sıralanır. | Karışık sırada iki kategoriden ürün veririz. Aynı kategorideki iki ürünün ad sırasını da denetleriz. |
| FR-3 | Her kategorinin toplam stok değeri gösterilir. | Aynı kategoride 3 adet 20 TL’lik ve 2 adet 15 TL’lik ürünün değeri 90 TL olmalı. |
| FR-4 | Yalnızca stoğu eşiğin altında kalan ürünler listelenir. | Eşik 5 iken 4 görünür, 5 ve 6 görünmez. |
| FR-5 | Sipariş ID’si, müşteri adı, ödeme yöntemi ve ürün kalemleri JSON’dan okunur. | Çok kalemli siparişte her ürünün kimliğini ve adedini denetleriz. |
| FR-6 | Boş sipariş, sıfır veya negatif adet, bilinmeyen ürün ya da ödeme yöntemi reddedilir. | Her kusur için ayrı bir sipariş veririz. Stok ve bakiye değişmez, sıradaki geçerli sipariş işlenir. |
| FR-7 | Sipariş en fazla 10 **farklı** ürün içerebilir. | 10 benzersiz ID kabul edilir, 11 reddedilir. On birinci satır daha önce geçen bir ID ise farklı ürün sayısı artmaz. |

### Ödeme ve eşzamanlı işleme

| Madde | Beklenen davranış | Nasıl doğrularız? |
| --- | --- | --- |
| FR-8 | Kredi kartı, banka havalesi ve cüzdan, ortak `Payer` arayüzü üzerinden çalışır. | Deneme amaçlı dördüncü yöntemi kaydederiz. Sipariş işleyicisinin kodu değişmeden çalışmalı. |
| FR-9 | Ödeme yöntemleri ortak davranışı struct gömme (embedding) ile paylaşır. | Üç yöntemin aynı gömülü tipin komisyon hesabını kullandığını kodda ve testte kontrol ederiz. |
| FR-10 | Bakiye yetersizse cüzdan ödemesi başarısız olur. | Gerekli tutardan bir kuruş eksik bakiye reddedilir, tam bakiye kabul edilir. |
| FR-11 | N worker goroutine, tamponlu sipariş kanalından iş alır ve sonuç kanalına yazar. | 1 ve 4 worker ile, kuyruk boyutu 1 iken, tüm işler kilitlenmeden sonuçlanmalı. Her işlenen sipariş için tek sonuç olmalı. |
| FR-12 | Önce stok ayrılır, sonra ödeme denenir. Ödeme başarısızsa stok geri verilir. | İkinci kalemin stoğu yetmezse ilk kalem değişmez ve ödeme çağrılmaz. Ödeme reddedilirse tüm kalemler eski miktarına döner. |
| FR-13 | Süreyi aşan sipariş zaman aşımı olarak işaretlenir. | Kontrollü olarak bekleyen ödeme ile süre sınırını aşarız. Tek zaman aşımı kaydı, sıfır ciro ve iade edilmiş stok bekleriz. |
| FR-14 | Ctrl+C yeni sipariş alımını durdurur. Devam eden işler tamamlanır ve sistem düzgün kapanır. | Kuyruk doluyken kesme sinyali veririz. Çalışan siparişler sonuçlanmalı, rapor ve log yazılıp dosyalar kapanmalı. |
| FR-15 | Bir siparişin paniği yalnız o siparişi başarısız kılar. | Tek worker ile ilk ödemede kontrollü panik oluştururuz. Stok geri gelmeli, ikinci sipariş aynı worker ile tamamlanmalı. |

### Yapılandırma, dosyalar ve terminal

| Madde | Beklenen davranış | Nasıl doğrularız? |
| --- | --- | --- |
| FR-16 | Worker sayısı, kuyruk boyutu, zaman aşımı, dosya yolları ve düşük stok eşiği ortamdan okunur. Tanımsızsa varsayılan kullanılır. | Tanımsız, geçerli ve hatalı değerleri ayrı ayrı deneriz. Geçersiz değerin hangi ayardan geldiği anlaşılmalı. |
| FR-17 | Çalışma sonunda gerekirse çıktı dizini oluşturulur. Güncel stok ve özet rapor JSON olarak yazılır. | Boş dizinden başlarız. İki dosyayı geri okur, tamamlanan, başarısız ve zaman aşımına uğrayan siparişleri, kategori cirosunu ve hata nedenlerini doğrularız. |
| FR-18 | İşlenen her sipariş için log dosyasına zaman damgalı bir satır eklenir. | Mevcut log satırları korunur. Yeni satır sayısı işlenen sipariş sayısına eşittir. |
| FR-19 | Numaralı metin menüsü beş işlem sunar. | Sırayla 1 ürün listesi, 2 kategori özeti, 3 düşük stok, 4 siparişleri işle ve 5 çıkış seçeneklerini deneriz. İşlem sonrası stok görünümünü yenileriz. |
| FR-20 | Hatalar anlaşılır biçimde gösterilir, işlem kontrolsüz biçimde çökmez. | Eksik dosya, bozuk JSON, geçersiz ortam değeri, bulunamayan ürün, yetersiz stok, ödeme hatası ve zaman aşımı için ayrı mesajları kontrol ederiz. |

## 2. Go paketleri ve sorumlulukları

Belge bir Go modülü, `cmd/` ve `internal/` ayrımı, arayüzler ve kompozisyon istiyor. Aşağıdaki paket adları öneridir. Tüm uygulama tek terminal programı olarak çalışır.

| Konum | Sorumluluk |
| --- | --- |
| `cmd/godepo/main.go` | Ayarları yükler, bağımlılıkları oluşturur, ödeme yöntemlerini kaydeder, menüyü başlatır ve kapanışı yönetir. |
| `internal/config` | Ortam değişkenlerini okur, varsayılanları uygular ve değerleri doğrular. |
| `internal/model` | Paketler arasında paylaşılan ürün, sipariş, sipariş kalemi, para ve sonuç tiplerini tanımlar. |
| `internal/inventory` | Ürünleri saklar, sıralı liste ve kategori değerlerini üretir, stok ayırma ve iade işlemlerini korur. |
| `internal/payment` | Üç ödeme yöntemini, gömülü komisyon hesabını ve cüzdan bakiyelerini yönetir. |
| `internal/processing` | Siparişi doğrular, stok ve ödeme adımlarını yürütür. Worker havuzunu ve zaman aşımını yönetir. |
| `internal/storage` | Ürün ve sipariş JSON dosyalarını okur, stok ve rapor JSON dosyalarını yazar, loga satır ekler. |
| `internal/report` | Sonuçları sayar, hata nedenlerini ve her kategorinin cirosunu toplar. |
| `internal/cli` | Numaralı menüyü, kullanıcı girdisini ve anlaşılır Türkçe mesajları yönetir. |

**Arayüz ve kompozisyon.** Sipariş işleyicisinin ihtiyaç duyduğu küçük arayüzleri `processing` paketinde tanımlayabiliriz. İşleyici stok ayırma ve iade işlemlerini bir arayüzden çağırır. Ödeme yöntemini `map[string]Payer` üzerinden seçer. Yeni bir ödeme için `Payer` davranışını sağlayan tip yazıp başlangıçta kaydetmek yeterlidir. Doğrulama da aynı kayıt tablosunu kullanır. Böylece ikinci bir yöntem listesi güncellemek gerekmez. Kredi kartı, havale ve cüzdan ortak komisyon hesabı için aynı struct’ı gömer.

**Go veri yapıları.** Sabit beş menü seçeneği için `[5]string` dizisi, sipariş kalemleri ve sıralı ürünler için slice, ürün kimliğinden stoğa erişim ve kategori toplamları için map, ilişkili alanlar için struct uygundur. Paketlerin yalnız dışarıdan gereken adları büyük harfle başlar. Kilitler, değiştirilebilir stok haritası ve yardımcı işlevler paket içinde kalır.

## 3. Eşzamanlı çalışma ve veri tutarlılığı

```text
Siparişleri oku → tamponlu iş kanalı → N worker → sonuç kanalı → tek sonuç okuyucusu
                                          │                       │
                               doğrula, stok ayır, öde        log ve rapor
                                          │                       │
                                  gerekirse iade et        güncel stok ve özet
```

### Bir sipariş nasıl işlenir?

1. **Doğrula.** Boş sepeti ve her satırdaki geçersiz adedi önce reddet. Sonra aynı ürünün adetlerini topla. Farklı ID sayısını, ürünleri ve ödeme yöntemini kontrol et. Böylece `+3` ve `-1` gibi iki satır tek bir geçerli kalem gibi görünmez.
2. **Stok ayır.** Tek bir kilit altında önce bütün kalemlerin yeterli olup olmadığını denetle. Hepsi uygunsa stokları birlikte düş. Kilidi bırak. Ödemeyi beklerken diğer siparişlerin stok erişimini engelleme.
3. **Ödemeyi dene.** Rezervasyondan hemen sonra, başarı kesinleşmezse stoğu bir kez iade edecek `defer` işlemini kur. Ödeme süresini siparişe ait `context` ile sınırla. Aynı cüzdanı kullanan siparişlerde bakiye kontrolünü ve düşümü aynı kilit altında yap.
4. **Sonucu kesinleştir.** Başarıda ayrılan stok satılmış olur. Ret, ödeme hatası, zaman aşımı veya tahsilat öncesindeki panikte rezervasyonu geri bırak. Zaman aşımından sonra arka planda tahsilat yapılmaması için ödeme işlemi süre sınırına uymalı. Tahsilat kesinleşmişse sonucu sonradan ikinci kez değiştirme.
5. **Tek sonuç gönder.** Her worker her siparişi ayrı bir fonksiyon çağrısında işler. `defer` ve `recover` bu çağrıda paniği hata sonucuna çevirir. Beklenen hatalar normal `error` dönüşleriyle taşınır. Sonuçları tek okuyucu toplar, böylece rapor haritalarını ve log dosyasını birden fazla worker aynı anda değiştirmez.

### Kapanış ve kanallar

- Üretici iş gönderirken `select` ile durdurma sinyalini de dinler. Kuyruk dolu olsa bile Ctrl+C’ye yanıt verir. İş kanalını üretici kapatır.
- Ctrl+C yeni iş başlatmayı durdurur. Kapalı bir kanalda hâlâ bekleyen siparişler olabilir. Bu yüzden worker da yeni işe başlamadan önce durdurma durumunu denetler. Çalışan siparişlerin kendi süre sınırları geçerli kalır. Yeni iş alımını durduran sinyal ile aktif ödemenin iptalini ayrı tutarız.
- Sonuçlar worker’lar çalışırken okunur. Tüm worker’lar bitince `sync.WaitGroup` bekleyen ayrı bir goroutine sonuç kanalını kapatır. Okuyucu kalan sonuçları tüketip son stok ve raporu yazar.
- Log yazılamazsa hata görünür olmalı. Sonuç okumayı ortada bırakmak, gönderim bekleyen worker’ların kapanmasını engelleyebilir.

### Elle doğrulanabilen bir örnek

Başlangıçta kırtasiyede 3 kalem (20 TL/adet), gıdada 2 paket çay (15 TL/adet) olsun. İlk müşteri 2 kalem ve 1 paket çay alsın. İkinci müşterinin cüzdan bakiyesi 1 kalem için yetersiz kalsın. Üçüncü müşterinin 1 paket çaylık siparişi zaman aşımına uğrasın.

| Kategori | Kalan stok | Kalan stok değeri | Günlük ciro |
| --- | ---: | ---: | ---: |
| Kırtasiye | 1 kalem | 20 TL | 40 TL |
| Gıda | 1 paket çay | 15 TL | 15 TL |
| Toplam | 2 ürün | 35 TL | 55 TL |

Sonuçta **1 tamamlanan, 1 başarısız, 1 zaman aşımı, 3 yeni log satırı** bekleriz. Başlangıç stok değeri 90 TL’dir. Sabit fiyat ve komisyonsuz ürün cirosu varsayımıyla 35 TL kalan değer ve 55 TL ciro bu tutarı doğrular.

## 4. Belgenin açık bıraktığı kararlar

Aşağıdaki tercihler öneridir. Uygulamada benimsediklerimizi kullanım örnekleriyle birlikte `README.md` içinde açıklayalım.

| Konu | Önerilen davranış |
| --- | --- |
| JSON alanları ve para | Ürünlerde `id`, `name`, `category`, `price_kurus`, `stock`. Siparişlerde `id`, `customer`, `payment_method`, `items`. Her kalemde `product_id` ve `quantity`. Para hesabında tam sayı kuruş kullan, ekranda TL göster. |
| Ödeme ve komisyon | Yerel ödeme simülasyonu kullan. Yöntem kodlarını `credit_card`, `bank_transfer`, `wallet` olarak belirle. Komisyon oranlarını yöntem oluşturulurken ver. Kategori cirosuna yalnız tamamlanan siparişlerin ürün bedellerini ekle. Siparişte birden çok kategori varsa tutarı kalemlerden dağıt. |
| Cüzdan | Örnek müşterilere önceden belirlenmiş başlangıç bakiyeleri tanımla. Müşteri adı aynıysa aynı bakiyeyi kullandır. Adların benzersiz kabul edildiğini örnek veriyle birlikte açıkla. |
| Zaman aşımı | Süreyi worker siparişi aldığında başlat. Kuyrukta bekleme süresini ayrı tut. Zaman aşımını başarısız sayısında tekrar sayma. |
| Ctrl+C sırasında kuyruk | Başlamış işleri bitir. Bekleyen işleri başlatma. Başlamamış sipariş sayısını ayrıca bildir, bunlara başarısız ödeme veya işlenmiş sipariş kaydı yazma. |
| Aynı dosyanın tekrar işlenmesi | Menüde aynı oturumda tamamlanan sipariş grubunun yanlışlıkla ikinci kez tahsil edilmesini önle. Girdi dosyalarını koru. |
| Dosya ve sipariş hataları | JSON okunamıyorsa dosya adını ve nedeni göster. Geçerli JSON içindeki kusurlu siparişi tek başına reddet, hatasını kaydet ve diğerlerine devam et. Tanımlanmayan ayarda varsayılanı kullan. Kullanıcı geçersiz bir değer girdiyse ilgili değişkenin adını göstererek güvenli biçimde dur. |
| Rapor dönemi | Bir çalışmayı bir günlük sipariş grubu kabul et. Çalışmanın tarihini ve sonuçlarını kaydet. Birden fazla çalışmayı birleştirmek için belgede bir kural yok. |

### Ortam değişkenleri için başlangıç önerisi

Belge ilk üç adı açıkça veriyor. Diğer adlar, dosya adları ve varsayılan değerler öneridir.

| Ortam değişkeni | Varsayılan | Kontrol |
| --- | --- | --- |
| `GODEPO_WORKERS` | `4` | Pozitif tam sayı |
| `GODEPO_QUEUE_SIZE` | `8` | Tamponlu kanal için pozitif tam sayı |
| `GODEPO_TIMEOUT_MS` | `2000` | Pozitif milisaniye |
| `GODEPO_LOW_STOCK_THRESHOLD` | `5` | Sıfır veya pozitif tam sayı |
| `GODEPO_PRODUCTS_PATH` | `data/products.json` | Okunabilir ürün dosyası |
| `GODEPO_ORDERS_PATH` | `data/orders.json` | Okunabilir sipariş dosyası |
| `GODEPO_OUTPUT_DIR` | `output` | Yoksa oluştur. Güncel stok için `products.json`, rapor için `report.json` yaz. |
| `GODEPO_LOG_PATH` | Çıktı dizininde `orders.log` | Önceki satırları koruyarak ekle. |

## 5. Geliştirme sırası ve sınamalar

1. **Ürün menüsünü çalıştır.** Go modülü, ayarlar, ürün modeli, örnek ürünler ve JSON okuma ile başla. 1, 2, 3 ve 5 numaralı seçenekleri çalıştır. Fiyat, kategori ve eşik kontrollerini test et.
2. **Bir siparişi baştan sona işle.** Sipariş okuma, doğrulama, stok ayırma, üç ödeme yöntemi ve iade akışını önce tek sipariş üzerinden doğrula. Kısmi stok eksikliğinde ödeme çağrılmadığını göster.
3. **Eşzamanlılığı ekle.** İş ve sonuç kanalları, worker’lar, süre sınırı, panik yönetimi ve Ctrl+C kapanışını birlikte sına. Son stok ve bakiye kurallarını farklı worker sayılarıyla karşılaştır.
4. **Raporu ve dosyaları tamamla.** Menüde 4 numaralı işlemi bağla. Güncel stok, JSON raporu ve logu elle hesaplanan örnekle karşılaştır. Dizin oluşturma ve yazma hatalarını dene.
5. **Teslim provasını yap.** Örnek veriyle normal çalışmayı ve Ctrl+C senaryosunu dene. Biçim, statik analiz ve veri yarışı kontrollerini çalıştır. README ve ZIP içeriğini kontrol et.

### Örnek veri planı

En az 12 ürünü birkaç kategoriye dağıtalım. Düşük stok eşiğinin hemen altında, eşiğe eşit ve hemen üstünde ürünler olsun. Başlangıç stokları, geçerli alışverişlerle birlikte 24. siparişin geçici rezervasyonunu da karşılayabilsin. İlk 15 sipariş için yeterli bakiye tanımlayalım. Yetersiz stok denemelerinde başlangıç stoğunu aşan miktarlar kullanalım. Böylece sonuç sayıları worker’ların sırasına bağlı kalmaz.

| Sipariş sırası | Senaryo | Beklenen sonuç |
| --- | --- | --- |
| 1–15 | Her ödeme yöntemiyle beşer alışveriş. Bunların arasında çok kategorili sepet, tam 10 farklı ürün ve 11 satırda 10 farklı ürün örnekleri var. | 15 tamamlanan |
| 16–18 | Sırasıyla boş sepet, sıfır adet ve negatif adet | 3 başarısız |
| 19–20 | Sırasıyla bilinmeyen ürün ve bilinmeyen ödeme yöntemi | 2 başarısız |
| 21 | 11 farklı ürün | 1 başarısız |
| 22–23 | Sırasıyla stoktan fazla tek kalem ve aynı ürünün toplamda stoğu aşan iki satırı | 2 başarısız |
| 24 | Ayrı bir müşterinin yetersiz cüzdan bakiyesi | 1 başarısız |
| 25 | İki farklı ürünün yalnızca ikincisinde yetersiz stok | 1 başarısız |

Kesintisiz ve süre aşımı olmayan koşuda hedef **15 tamamlanan, 10 başarısız, 0 zaman aşımı ve 25 yeni log satırı**. Panik ve zaman aşımını ayrı testlerde, `Payer` arayüzünü uygulayan kontrollü bir test tipiyle üretelim. Böylece örnek veriye özel ödeme yöntemleri veya sipariş ID’lerine göre çalışan test koşulları eklemeyiz.

### Kritik eşzamanlılık testleri

- Tek bir ürünün stoğu 1 iken 20 geçerli sipariş aynı ürünü istesin. Ödemeler başarılı olabiliyorsa tam 1 satış, 19 yetersiz stok sonucu ve 0 kalan stok beklenir. Hangi siparişin kazandığına bağlı test yazma.
- Aynı cüzdanda 100 TL varken eşzamanlı iki siparişin her biri toplam 75 TL tahsil etmeyi denesin. Stok yeterliyse 1 başarı, 1 ret ve 25 TL bakiye beklenir.
- Tek worker ile aynı üründe önce yetersiz bakiye, sonra başarılı ödeme dene. İlk siparişin iade ettiği stok ikincisine yetmeli. Aynı deneyi panik ve zaman aşımıyla tekrarla.
- Kesintisiz çalışmada okunan sipariş sayısı, tamamlanan + başarısız + zaman aşımı sayısına eşit olmalı. Ctrl+C halinde başlanmamış siparişleri bu toplama ayrıca ekle. İşlenen her sipariş için tam bir log satırı bulunmalı.

## 6. Kurallar ve teslim kontrol listesi

- [x] Tek Go modülü var. Kod `cmd/` ve `internal/` altında. Yalnız paket dışından gereken öğeler dışa açık.
- [x] Yalnız standart kütüphane kullanılıyor. `go.mod` içinde üçüncü taraf modül yok. Dosya işlemleri `os`, JSON işlemleri `encoding/json` ile yapılıyor. Yapılandırma ortamdan okunuyor.
- [x] Değişken, sabit, tip, döngü, koşul, fonksiyon, array, slice, map ve struct gerçek kullanım yerlerinde gösteriliyor.
- [x] Arayüzler, kompozisyon ve struct gömme kullanılıyor. İşleme kodu somut ödeme ve stok uygulamalarına bağlanmıyor.
- [x] Hatalar denetleniyor. `_` ile hata atlanmıyor. Zorunlu istisna varsa nedeni yorumda açıklanıyor. `defer`, `panic` ve `recover` kullanımı siparişlerin birbirini etkilemesini önlüyor.
- [x] Goroutine’ler, tamponlu kanal ve `select` kullanılıyor. Eşzamanlı çalışma veri yarışı üretmiyor.
- [x] `data/products.json` en az **12 ürün**, `data/orders.json` hatalı durumlar dahil en az **25 sipariş** içeriyor. Örnek siparişler geçerli JSON içinde olmalı ki hatalı siparişler tek tek sınanabilsin.
- [x] `gofmt -l .` çıktı vermiyor. `go vet ./...` başarılı. `go run -race ./cmd/godepo` ile siparişler işlenirken veri yarışı bildirilmiyor. Ek doğrulama olarak `go test ./...` ve `go test -race ./...` çalıştırılabilir.
- [x] Ödev bireysel. Resmî Go belgeleri ve Go by Example dışındaki kullanılan kaynaklar `README.md` içinde belirtiliyor. Yapay zekâ desteğinin kapsamı README içinde açıklandı.
- [ ] Teslim tek ZIP dosyası. Dosya adı yüklemeden önce dersin teslim ekranındaki yönergeyle karşılaştırılıyor.

**Teslim adı.** Yönergede şablon ve örnek ayrıştırıcılarda farklılık gösteriyor. Örnekteki biçim `<ogrencino>_<ad>_<soyad>_ceng434_2026.zip`. Deneme için hazırlanan kaynak ZIP’i kimlik bilgisi içermez. Teslimden önce özgün yönergedeki ad biçimini kontrol edin.

**Yerel ortam notu.** Windows üzerinde testler MSYS2 UCRT64 ile çalıştırıldı. Programın kendisini çalıştırmak için Go veya C derleyicisi kurulması gerekmez.
