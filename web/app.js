const weatherForm = document.getElementById("weather-form");
const regionSelect = document.getElementById("region-select");
const adm4Input = document.getElementById("adm4-input");
const submitBtn = document.getElementById("submit-btn");

const loadingBox = document.getElementById("loading-box");
const errorBox = document.getElementById("error-box");
const errorTitle = document.getElementById("error-title");
const errorMessage = document.getElementById("error-message");
const retryBtn = document.getElementById("retry-btn");

const summarySection = document.getElementById("summary-section");
const locationTitle = document.getElementById("location-title");
const locationMeta = document.getElementById("location-meta");
const cacheBadge = document.getElementById("cache-badge");
const categoryBadge = document.getElementById("category-badge");
const statAvg = document.getElementById("stat-avg");
const statMin = document.getElementById("stat-min");
const statMax = document.getElementById("stat-max");
const statSlots = document.getElementById("stat-slots");

const forecastSection = document.getElementById("forecast-section");
const fetchedAt = document.getElementById("fetched-at");
const forecastGrid = document.getElementById("forecast-grid");
const historyList = document.getElementById("history-list");

let lastRequestedADM4 = "";

// Memuat daftar wilayah dropdown dari endpoint GET /api/regions
async function loadRegions() {
  try {
    const response = await fetch("/api/regions");
    if (!response.ok) return;

    const data = await response.json();
    const regions = data.regions || [];

    regions.forEach((item) => {
      const option = document.createElement("option");
      option.value = item.adm4;
      option.textContent = `${item.nama} — ${item.wilayah} (${item.adm4})`;
      regionSelect.appendChild(option);
    });
  } catch (err) {
    console.error("Gagal memuat daftar wilayah:", err);
  }
}

// Memuat 10 riwayat pencarian terakhir dari endpoint GET /api/history
async function loadHistory() {
  try {
    const response = await fetch("/api/history");
    if (!response.ok) return;

    const data = await response.json();
    const items = data.history || [];

    historyList.innerHTML = "";
    if (items.length === 0) {
      historyList.innerHTML = '<span class="meta-text">Belum ada riwayat pencarian.</span>';
      return;
    }

    items.forEach((item) => {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "history-chip";
      btn.textContent = `${item.label} (${item.adm4}) · ${item.diakses_pada}`;
      btn.addEventListener("click", () => {
        adm4Input.value = item.adm4;
        regionSelect.value = item.adm4;
        fetchWeather(item.adm4);
      });
      historyList.appendChild(btn);
    });
  } catch (err) {
    console.error("Gagal memuat riwayat pencarian:", err);
  }
}

// Mengambil prakiraan cuaca dari server Go menggunakan fetch() + try-catch
async function fetchWeather(adm4) {
  lastRequestedADM4 = adm4;
  setLoading(true);
  hideError();

  try {
    const response = await fetch(`/api/weather?adm4=${encodeURIComponent(adm4)}`);
    const payload = await response.json().catch(() => ({}));

    if (!response.ok) {
      const statusText = `HTTP ${response.status}`;
      const message = payload.message || "Gagal mengambil data cuaca dari server.";
      const allowRetry = response.status >= 500;
      showError(`${statusText} — ${payload.error || "ERROR"}`, message, allowRetry);
      hideWeatherResult();
      return;
    }

    renderWeather(payload);
    loadHistory();
  } catch (err) {
    showError(
      "Koneksi Terputus",
      "Tidak dapat menghubungi server lokal Go. Pastikan server sedang berjalan lalu coba lagi.",
      true
    );
    hideWeatherResult();
  } finally {
    setLoading(false);
  }
}

// Menampilkan ringkasan suhu dan kartu prakiraan per 3 jam ke halaman
function renderWeather(data) {
  const lokasiLengkap = [data.desa, data.kecamatan, data.kotkab, data.provinsi]
    .filter(Boolean)
    .join(", ");

  locationTitle.textContent = lokasiLengkap || data.adm4;
  locationMeta.textContent = `Kode ADM4: ${data.adm4} · Zona Waktu: ${data.timezone || "WIB"}`;

  cacheBadge.textContent = data.from_cache ? "Cache Lokal (10m)" : "Live API BMKG";
  cacheBadge.className = `badge ${data.from_cache ? "badge-cache" : "badge-live"}`;

  const kategori = data.ringkasan?.kategori_suhu || "-";
  categoryBadge.textContent = `Kategori: ${kategori}`;
  categoryBadge.className = `badge badge-${kategori.toLowerCase()}`;

  statAvg.textContent = `${data.ringkasan.suhu_rata_rata} °C`;
  statMin.textContent = `${data.ringkasan.suhu_min} °C`;
  statMax.textContent = `${data.ringkasan.suhu_max} °C`;
  statSlots.textContent = `${data.ringkasan.total_slot} slot`;

  fetchedAt.textContent = `Diperbarui: ${data.diambil_pada} · ${data.sumber_data}`;

  forecastGrid.innerHTML = "";
  (data.prakiraan || []).forEach((slot) => {
    const card = document.createElement("article");
    card.className = "forecast-item";

    const iconHTML = slot.image
      ? `<img src="${slot.image}" alt="${slot.weather_desc}" class="forecast-icon" loading="lazy" />`
      : "";

    card.innerHTML = `
      <div class="forecast-top">
        <span class="forecast-time">${slot.local_datetime}</span>
        ${iconHTML}
      </div>
      <div class="forecast-temp">${slot.t} °C</div>
      <div class="forecast-desc">${slot.weather_desc}</div>
      <ul class="forecast-details">
        <li>Kelembapan: <strong>${slot.hu}%</strong></li>
        <li>Angin: <strong>${slot.ws} km/jam (${slot.wd})</strong></li>
        <li>Tutupan Awan: <strong>${slot.tcc}%</strong></li>
        <li>Jarak Pandang: <strong>${slot.vs_text || "-"}</strong></li>
      </ul>
    `;

    forecastGrid.appendChild(card);
  });

  summarySection.classList.remove("hidden");
  forecastSection.classList.remove("hidden");
}

function setLoading(isLoading) {
  submitBtn.disabled = isLoading;
  submitBtn.textContent = isLoading ? "Memuat..." : "Cek Cuaca";
  loadingBox.classList.toggle("hidden", !isLoading);
}

function showError(title, message, showRetry) {
  errorTitle.textContent = title;
  errorMessage.textContent = message;
  retryBtn.classList.toggle("hidden", !showRetry);
  errorBox.classList.remove("hidden");
}

function hideError() {
  errorBox.classList.add("hidden");
}

function hideWeatherResult() {
  summarySection.classList.add("hidden");
  forecastSection.classList.add("hidden");
}

// Saat dropdown diubah, otomatis isi input adm4 dan ambil data cuaca
regionSelect.addEventListener("change", () => {
  if (regionSelect.value) {
    adm4Input.value = regionSelect.value;
    fetchWeather(regionSelect.value);
  }
});

// Kirim request ke server Go tanpa memblokir input kosong agar status HTTP 400 terlihat di DevTools
weatherForm.addEventListener("submit", (event) => {
  event.preventDefault();
  fetchWeather(adm4Input.value.trim());
});

retryBtn.addEventListener("click", () => {
  fetchWeather(lastRequestedADM4);
});

// Inisialisasi awal saat halaman dibuka
loadRegions();
loadHistory();
