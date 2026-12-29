package main

import (
	"bufio"
	"log"
	"net/http"
	"os"
        "regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	mutex             sync.Mutex
	nginxLogFilePath = "/var/log/nginx/access.log"
)

func main() {
	// Register Prometheus metrics
	prometheus.MustRegister(nginxRequestsTotal)
        prometheus.MustRegister(nginxbytesSentTotal)
	prometheus.MustRegister(nginxbytesReceivedTotal)
        prometheus.MustRegister(nginxclientrequestsTotal)

        // Set up HTTP handler to expose metrics.
	http.Handle("/metrics", promhttp.Handler())
    
	// Start HTTP server to expose metrics
        log.Println("Starting NGINX log exporter on :8100/metrics")
	log.Fatal(http.ListenAndServe(":8100", nil))
}

// Prometheus metric: NGINX Logs
var (
	nginxRequestsTotal = prometheus.NewCounterVec(
         	prometheus.CounterOpts{
		        Name: "nginx_requests_total",
		        Help: "Total number of requests handled by NGINX load balancer.",
	        },
	        []string{"backend", "status", "status_code"},
        )
        nginxbytesSentTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "nginx_bytes_sent_total",
			Help: "Total number of bytes sent by NGINX load balancer.",
		},
		[]string{"backend"},
	)
	nginxbytesReceivedTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "nginx_bytes_received_total",
			Help: "Total number of bytes received by NGINX load balancer.",
		},
		[]string{"backend"},
	)
        nginxclientrequestsTotal = prometheus.NewCounterVec(
                prometheus.CounterOpts{
                        Name: "nginx_client_requests_total",
                        Help: "Total number of requests from the client nodes to NGINX load balancer.",
                },
                []string{"frontend", "status", "status_code"},
        )
)

// Function to read NGINX log file and update metrics
func readNginxLogFile() {
	mutex.Lock()
	defer mutex.Unlock()

	file, err := os.Open(nginxLogFilePath)
	if err != nil {
		log.Printf("Error opening NGINX log file: %v", err)
		return
	}
	defer file.Close()

	// Reset metrics before reloading
	nginxRequestsTotal.Reset()
        nginxbytesSentTotal.Reset()
        nginxbytesReceivedTotal.Reset()
        nginxclientrequestsTotal.Reset()

	// Create a scanner to read the log file line by line.
	scanner := bufio.NewScanner(file)

        // Regular expression for matching NGINX load balancer log lines
	re := regexp.MustCompile(`^(\S+) \[(.*?)\] (\S+) (\d+) (\d+) (\d+) (\d+\.\d+) (.+)$`)

	// Iterate over each line in the log file.
	for scanner.Scan() {
		line := scanner.Text()

                // Parse the NGINX load balancer log line
		match := re.FindStringSubmatch(line)
		if match == nil {
			log.Printf("Failed to parse NGINX log line: %s", line)
			continue
		}

		// Parse log line and update metrics.
		fields := strings.Fields(line)
                if len(fields) < 9 || len(fields) > 13 {
                        log.Printf("Invalid log line: %s", line)
                        return
                } 

                backend := "" 
        
                switch len(fields) {

                  case 9:
                    backend = fields[8]

                  case 10:
                    b1 := fields[8]
                    b2 := fields[9]
                    backend = b1+b2
  
                  case 11:
                    b1 := fields[8]
                    b2 := fields[9]
                    b3 := fields[10]
                    backend = b1+b2+b3
     
                  case 12:
                    b1 := fields[8]
                    b2 := fields[9]
                    b3 := fields[10]
                    b4 := fields[11]
                    backend = b1+b2+b3+b4

                  case 13:
                    b1 := fields[8]
                    b2 := fields[9]
                    b3 := fields[10]
                    b4 := fields[11]
                    b5 := fields[12]
                    backend = b1+b2+b3+b4+b5
                }
	        status := fields[3]
                status_code := fields[4]
                frontend := fields[0]
	        bytesSent, err := strconv.ParseFloat(fields[4], 64)
	        if err != nil {
		        log.Printf("Failed to parse bytes sent: %v", err)
		        return
	        }
	        bytesReceived, err := strconv.ParseFloat(fields[5], 64)
	        if err != nil {
		        log.Printf("Failed to parse bytes received: %v", err)
		        return
	        }

	        nginxRequestsTotal.WithLabelValues(backend, status, status_code).Inc()
	        nginxbytesSentTotal.WithLabelValues(backend).Add(bytesSent)
	        nginxbytesReceivedTotal.WithLabelValues(backend).Add(bytesReceived)
	        nginxclientrequestsTotal.WithLabelValues(frontend, status, status_code).Inc()
        }		
	if err := scanner.Err(); err != nil {
		log.Printf("Error scanning NGINX log file: %v", err)
	}
}

func init() {
	// Run readNginxLogFile on every scrape
	prometheus.Register(prometheus.NewGaugeFunc(
		prometheus.GaugeOpts{
			Name: "nginx_log_exporter_last_scrape_time",
			Help: "UNIX timestamp of the last scrape time of the nginx log exporter.",
		},
		func() float64 {
			readNginxLogFile()
			return float64(time.Now().Unix())
		},
	))
}

