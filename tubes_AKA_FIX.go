package main

import (
	"fmt"
	"html/template"
	"net/http"
	"sort"
	"strconv"
	"time"
)

var recOps int64

func tanggaIterative(n int) (int, int) {
	localIterOps := 0 //jumlahOperasiDikunjungi
	current := 0      //nilai untuk tangga ke-n
	prev2 := 1        //nilai untuk tangga ke-1
	prev1 := 2        //nilai untuk tangga ke-2
	for i := 1; i <= n; i++ {
		localIterOps++          //hitung operasi kunjungan
		current = prev1 + prev2 //hitung cara ke-n
		prev2 = prev1           //geser prev2 ke prev1
		prev1 = current         //geser prev1 ke current
	}

	return current, localIterOps
}

func tanggaRecursive(n int) int {
	recOps++ //hitung operasi kunjungan
	if n == 1 {
		return 1 //hanya 1 cara untuk tangga ke-1
	}
	if n == 2 {
		return 2 //hanya 2 cara untuk tangga ke-2
	}
	return tanggaRecursive(n-1) + tanggaRecursive(n-2) //rekursi untuk tangga ke-n
}

// ---------------- DATA STORAGE ----------------

type Point struct {
	Input    int
	Result   int
	RecTime  float64
	IterTime float64
	RecOps   int64
	IterOps  int64
}

var history []Point

// ---------------- TEMPLATE HTML ----------------

var page = template.Must(template.New("page").Parse(`
<!DOCTYPE html>
<html>
<head>
    <title>Climbing Stairs Problem Analysis</title>
    <script src="https://cdn.jsdelivr.net/npm/chart.js"></script>
    <style>
        body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; margin: 40px; background-color: #f0f2f5; }
        h2 { color: #343a40; border-bottom: 2px solid #343a40; padding-bottom: 10px; }
        .description { background: #e9ecef; padding: 15px; border-left: 5px solid #343a40; margin-bottom: 20px; border-radius: 4px; }
        form { background: white; padding: 20px; border-radius: 8px; box-shadow: 0 4px 6px rgba(0,0,0,0.1); display: inline-block; }
        input, button { padding: 10px; font-size: 16px; margin: 5px 0; }
        button { cursor: pointer; background-color: #343a40; color: white; border: none; border-radius: 4px; }
        button:hover { background-color: #23272b; }
        button[type="button"] { background-color: #6c757d; }
        .chart-container { display: flex; justify-content: space-between; margin-top: 30px; }
        .chart { width: 48%; background: white; padding: 15px; border-radius: 8px; box-shadow: 0 4px 6px rgba(0,0,0,0.1); }
        .table-container { margin-top: 40px; background: white; padding: 20px; border-radius: 8px; box-shadow: 0 4px 6px rgba(0,0,0,0.1); }
        table { width: 100%; border-collapse: collapse; margin-top: 10px; }
        th, td { padding: 12px; text-align: center; border-bottom: 1px solid #ddd; }
        th { background-color: #343a40; color: white; }
        tr:hover { background-color: #f1f1f1; }
    </style>
</head>
<body>

<h2>Climbing Stairs: Robot Logic Analysis</h2>

<div class="description">
    <strong>Skenario:</strong> Robot harus mencapai puncak tangga ke-N.<br>
    <strong>Aturan:</strong> Hanya boleh melangkah <b>1 tangga</b> atau <b>2 tangga</b> sekaligus.<br>
    <strong>Rumus:</strong> <code>Ways(N) = Ways(N-1) + Ways(N-2)</code>
</div>

<form method="POST">
    <label>Jumlah Anak Tangga (N):</label><br>
    <input type="number" name="n_value" placeholder="Contoh: 10" required>
    <br>
    <button type="submit">Hitung Kemungkinan</button>
    <button type="button" onclick="document.querySelector('input[name=n_value]').value = Math.floor(Math.random() * 30) + 1">Random (Small)</button>
</form>

<div class="chart-container">
    <div class="chart">
        <h3>Time Complexity (Milliseconds)</h3> <canvas id="timeChart"></canvas>
    </div>
    <div class="chart">
        <h3>Operation Count (Tree Nodes vs Loops)</h3>
        <canvas id="opsChart"></canvas>
    </div>
</div>

<div class="table-container">
    <h3>Hasil Perhitungan (Ways to Climb)</h3>
    <table>
        <thead>
            <tr>
                <th>Tangga (N)</th>
                <th>Total Cara Berbeda</th>
                <th>Iterative Time (ms)</th> <th>Recursive Time (ms)</th> <th>Iter Ops (Loop)</th>
                <th>Rec Ops (Tree Nodes)</th>
            </tr>
        </thead>
        <tbody>
            {{range .History}}
            <tr>
                <td><b>{{.Input}}</b></td>
                <td style="color: #28a745; font-weight: bold;">{{.Result}}</td> 
                <td>{{printf "%.5f" .IterTime}} ms</td>
                <td>{{printf "%.5f" .RecTime}} ms</td>
                <td>{{.IterOps}}</td>
                <td>{{.RecOps}}</td>
            </tr>
            {{end}}
        </tbody>
    </table>
</div>

<script>
const labels = [{{range .History}}{{.Input}},{{end}}];
const recTimeData = [{{range .History}}{{.RecTime}},{{end}}];
const iterTimeData = [{{range .History}}{{.IterTime}},{{end}}];
const recOpsData = [{{range .History}}{{.RecOps}},{{end}}];
const iterOpsData = [{{range .History}}{{.IterOps}},{{end}}];

const ctxTime = document.getElementById('timeChart').getContext('2d');
new Chart(ctxTime, {
    type: 'line',
    data: {
        labels: labels,
        datasets: [{
            label: 'Recursive (ms)',
            data: recTimeData,
            borderColor: '#dc3545', // Red
            backgroundColor: '#dc3545',
            fill: false,
            tension: 0.3
        }, {
            label: 'Iterative (ms)',
            data: iterTimeData,
            borderColor: '#28a745', // Green
            backgroundColor: '#28a745',
            fill: false,
            tension: 0.3
        }]
    },
    options: { responsive: true }
});

const ctxOps = document.getElementById('opsChart').getContext('2d');
new Chart(ctxOps, {
    type: 'line',
    data: {
        labels: labels,
        datasets: [{
            label: 'Recursive Ops',
            data: recOpsData,
            borderColor: '#dc3545',
            fill: false,
            tension: 0.3
        }, {
            label: 'Iterative Ops',
            data: iterOpsData,
            borderColor: '#28a745',
            fill: false,
            tension: 0.3
        }]
    },
    options: { responsive: true }
});
</script>

</body>
</html>
`))

// ---------------- HANDLER ----------------

func handler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		nStr := r.FormValue("n_value")
		n, _ := strconv.Atoi(nStr)

		// --- 1. UKUR ITERATIF ---
		// Panggil fungsi iteratif
		_, opsCount := tanggaIterative(n)
		currentIterOps := int64(opsCount)

		// Benchmark Waktu Iteratif (Loop banyak kali agar terukur)
		count := 50000
		startIter := time.Now()
		for i := 0; i < count; i++ {
			tanggaIterative(n)
		}
		totalDurationNs := time.Since(startIter).Nanoseconds()
		avgNs := float64(totalDurationNs) / float64(count)
		iterTimeMs := avgNs / 1000000.0

		// --- 2. UKUR REKURSIF ---
		recOps = 0 // Reset counter global

		// Benchmark Waktu Rekursif (Hanya 1 kali run, karena eksponensial bisa sangat lambat jika N > 30)
		startRec := time.Now()
		resultVal := tanggaRecursive(n)
		recDurationNs := time.Since(startRec).Nanoseconds()
		currentRecOps := recOps

		recTimeMs := float64(recDurationNs) / 1000000.0

		// Simpan ke history
		history = append(history, Point{
			Input:    n,
			Result:   resultVal,
			RecTime:  recTimeMs,
			IterTime: iterTimeMs,
			RecOps:   currentRecOps,
			IterOps:  currentIterOps,
		})

		// Sort history agar grafik rapi (ascending N)
		sort.Slice(history, func(i, j int) bool {
			return history[i].Input < history[j].Input
		})
	}

	page.Execute(w, struct {
		History []Point
	}{
		History: history,
	})
}

// ---------------- MAIN ----------------

func main() {
	http.HandleFunc("/", handler)
	fmt.Println("Server Climbing Stairs running at http://localhost:8081")
	http.ListenAndServe(":8081", nil)
}
