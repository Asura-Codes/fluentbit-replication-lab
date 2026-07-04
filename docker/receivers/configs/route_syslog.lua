function route_syslog(tag, timestamp, record)
    local sd = record["extradata"] or ""
    local level = string.match(sd, 'level="([^"]+)"')
    local prefix = "normal"
    if level == "WARN" or level == "ERROR" then
        prefix = "critical"
    end
    local line = string.format("<%s>1 %s %s %s %s %s %s %s",
        record["pri"] or "",
        record["time"] or "",
        record["host"] or "",
        record["ident"] or "",
        record["pid"] or "",
        record["msgid"] or "",
        sd,
        record["message"] or "")
    local minute = os.date("!%Y%m%d_%H%M")
    return 1, timestamp, {
        syslog_line = line,
        new_tag = string.format("%s_output_%s", prefix, minute)
    }
end
