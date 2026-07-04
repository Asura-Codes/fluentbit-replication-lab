function format_syslog(tag, timestamp, record)
    local pri = 14
    local ver = 1
    local ts = record["timestamp"] or os.date("!%Y-%m-%dT%H:%M:%S.000000Z")
    local hostname = record["producer_id"] or "unknown-producer"
    local app = record["logger"] or "log-generator"
    local pid = tostring(record["sequence"] or "-")
    local recv = record["receiver_id"] or "-"
    local prod = record["producer_id"] or "unknown"
    local gen = record["generation_id"] or "-"
    local seqid = record["seq_id"] or "-"
    local trace = record["trace_id"] or "-"
    local msg = record["message"] or ""
    local level = record["level"] or "INFO"
    local syslog = string.format(
        "<%d>%d %s %s %s %s - [receiver@12345 " ..
        "receiver_id=\"%s\" producer_id=\"%s\" " ..
        "generation_id=\"%s\" seq_id=\"%s\" " ..
        "trace_id=\"%s\" level=\"%s\"] %s",
        pri, ver, ts, hostname, app, pid,
        recv, prod, gen, seqid, trace, level, msg)
    local minute = os.date("!%Y%m%d_%H%M")
    return 1, timestamp, { syslog_line = syslog, new_tag = string.format("output_%s", minute) }
end
