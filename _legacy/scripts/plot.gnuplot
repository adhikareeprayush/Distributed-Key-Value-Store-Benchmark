# Plot benchmark throughput and p95 latency by consistency mode.
# Usage: gnuplot -f scripts/plot.gnuplot

csv="bench/results/summary.csv"
out="bench/results/throughput.png"

set datafile separator comma
set terminal pngcairo size 900,500
set output out
set title "kvstore YCSB Workload A"
set xlabel "Consistency mode"
set ylabel "Throughput (ops/s)"
set style data histograms
set style histogram cluster gap 1
set style fill solid border -1
set boxwidth 0.8
set xtics rotate by -20

stats csv using 8:name "throughput" nooutput

plot csv using 0:8:xtic(1) with boxes lc rgb "#4C78A8" title "throughput (ops/s)"
