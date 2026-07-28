#!/bin/zsh
set -eu
set -o pipefail

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
EXP_ROOT=$(CDPATH= cd -- "$SCRIPT_DIR/.." && pwd)
PROJECT_ROOT=$(CDPATH= cd -- "$EXP_ROOT/../.." && pwd)
FLOWDROID_JAR="$EXP_ROOT/tools/soot-infoflow-cmd-2.15.1-jar-with-dependencies.jar"
PLATFORM_JAR="/Users/zcy/Library/Android/sdk/platforms/android-36.1/android.jar"
SOURCES_SINKS="$EXP_ROOT/config/sources-sinks.txt"
SUMMARY_DIR="$EXP_ROOT/tools/stubdroid/summariesManual"
SANDBOX_PROFILE="$EXP_ROOT/config/deny-network.sb"
JAVA_BIN="/usr/bin/java"
TIME_BIN="/usr/bin/time"
SANDBOX_BIN="/usr/bin/sandbox-exec"
RG_BIN="/Applications/ChatGPT.app/Contents/Resources/rg"
FORMAL_ROOT="$EXP_ROOT/runs/formal"

for required in "$FLOWDROID_JAR" "$PLATFORM_JAR" "$SOURCES_SINKS" \
    "$SUMMARY_DIR" "$SANDBOX_PROFILE" "$JAVA_BIN" "$TIME_BIN" \
    "$SANDBOX_BIN" "$RG_BIN"; do
    if [ ! -e "$required" ]; then
        echo "Missing experiment input: $required" >&2
        exit 1
    fi
done

run_once() {
    fixture=$1
    run_number=$2
    apk="$EXP_ROOT/build/$fixture/$fixture-signed.apk"
    run_dir="$FORMAL_ROOT/$fixture/run-$run_number"

    mkdir -p "$run_dir"
    : > "$run_dir/console.log"

    start_epoch=$(date +%s)
    start_utc=$(date -u +"%Y-%m-%dT%H:%M:%SZ")

    set +e
    "$TIME_BIN" -l \
        "$SANDBOX_BIN" -f "$SANDBOX_PROFILE" \
        "$JAVA_BIN" -Xmx8g \
        -jar "$FLOWDROID_JAR" \
        -a "$apk" \
        -p "$PLATFORM_JAR" \
        -s "$SOURCES_SINKS" \
        -o "$run_dir/result.xml" \
        -cp -ps -ol -ls -sp \
        -tw STUBDROID \
        -t "$SUMMARY_DIR" \
        -cg SPARK \
        -mt 4 \
        -dt 600 \
        -ct 600 \
        -rt 600 \
        2>&1 | tee "$run_dir/console.log"
    process_status=${pipestatus[1]}
    set -e

    end_epoch=$(date +%s)
    end_utc=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
    elapsed_seconds=$((end_epoch - start_epoch))

    {
        echo "fixture=$fixture"
        echo "run_number=$run_number"
        echo "start_utc=$start_utc"
        echo "end_utc=$end_utc"
        echo "wall_clock_seconds=$elapsed_seconds"
        echo "process_exit_code=$process_status"
        echo "network_policy=deny network* (macOS sandbox-exec)"
        echo "java=$JAVA_BIN -Xmx8g"
        echo "flowdroid=2.15.1"
        echo "max_threads=4"
        echo "phase_timeouts_seconds=600"
    } > "$run_dir/run-metadata.txt"

    analysis_status="complete"
    engine_result_artifact="xml_emitted"
    if [ "$process_status" -ne 0 ]; then
        analysis_status="incomplete_process_failure"
    elif "$RG_BIN" -q \
        "The data flow analysis has failed|\\[main\\] ERROR|OutOfMemoryError" \
        "$run_dir/console.log"; then
        analysis_status="incomplete_logged_error"
    elif [ "$fixture" = "positive" ]; then
        if [ ! -s "$run_dir/result.xml" ]; then
            analysis_status="incomplete_missing_result"
        elif ! "$RG_BIN" -q \
            "Found 1 leaks from 1 sources" "$run_dir/console.log"; then
            analysis_status="incomplete_unexpected_positive_count"
        fi
    elif [ "$fixture" = "negative" ]; then
        if ! "$RG_BIN" -q \
            "Found 0 leaks from 0 sources" "$run_dir/console.log"; then
            analysis_status="incomplete_missing_zero_result_marker"
        elif [ ! -s "$run_dir/result.xml" ]; then
            engine_result_artifact="not_emitted_for_zero_results"
        fi
    fi

    echo "engine_result_artifact=$engine_result_artifact" \
        >> "$run_dir/run-metadata.txt"
    echo "$analysis_status" > "$run_dir/analysis-status.txt"
    if [ "$analysis_status" != "complete" ]; then
        echo "Formal run failed: $fixture run $run_number ($analysis_status)" >&2
        return 1
    fi
}

cd "$PROJECT_ROOT"
for fixture in positive negative; do
    for run_number in 1 2 3; do
        run_once "$fixture" "$run_number"
    done
done

echo "Completed six formal EXP-001 FlowDroid runs."
