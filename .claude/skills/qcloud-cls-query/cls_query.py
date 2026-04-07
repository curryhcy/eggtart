#!/usr/bin/env python3
"""Query Tencent Cloud CLS logs via SearchLog API."""

import argparse
import json
import os
import sys
from datetime import datetime

from tencentcloud.common import credential
from tencentcloud.common.profile.client_profile import ClientProfile
from tencentcloud.common.profile.http_profile import HttpProfile
from tencentcloud.cls.v20201016 import cls_client, models


def parse_time(time_str: str) -> int:
    """Parse human-readable time string to Unix timestamp in milliseconds."""
    for fmt in ("%Y-%m-%d %H:%M:%S.%f", "%Y-%m-%d %H:%M:%S", "%Y-%m-%d %H:%M", "%Y-%m-%d"):
        try:
            dt = datetime.strptime(time_str, fmt)
            return int(dt.timestamp() * 1000)
        except ValueError:
            continue
    print(f"Error: cannot parse time: {time_str}", file=sys.stderr)
    print("Supported formats: YYYY-MM-DD, YYYY-MM-DD HH:MM, YYYY-MM-DD HH:MM:SS", file=sys.stderr)
    sys.exit(1)


def build_client(region: str):
    """Build CLS client from environment credentials."""
    secret_id = os.environ.get("TENCENTCLOUD_SECRET_ID")
    secret_key = os.environ.get("TENCENTCLOUD_SECRET_KEY")
    if not secret_id or not secret_key:
        print("Error: set TENCENTCLOUD_SECRET_ID and TENCENTCLOUD_SECRET_KEY env vars", file=sys.stderr)
        sys.exit(1)

    cred = credential.Credential(secret_id, secret_key)
    http_profile = HttpProfile(endpoint="cls.tencentcloudapi.com")
    client_profile = ClientProfile(httpProfile=http_profile)
    return cls_client.ClsClient(cred, region, client_profile)


def is_analysis_query(query: str) -> bool:
    """Check if query contains SQL aggregation (pipe to select)."""
    return "| select " in query.lower() or "|select " in query.lower()


def query_logs(client, topic_id: str, from_ts: int, to_ts: int,
               query: str = "*", limit: int = 100, sort: str = "desc"):
    """Query CLS logs, handling pagination via Context.

    For SQL aggregation queries (containing '| select'), returns parsed
    AnalysisRecords instead of Results, since CLS puts aggregation output there.
    """
    all_results = []
    context = None
    use_analysis = is_analysis_query(query)

    while True:
        req = models.SearchLogRequest()
        req.TopicId = topic_id
        req.From = from_ts
        req.To = to_ts
        req.Query = query
        req.Limit = limit
        req.Sort = sort
        req.SyntaxRule = 1
        req.UseNewAnalysis = True
        if context:
            req.Context = context

        resp = client.SearchLog(req)
        resp_obj = json.loads(resp.to_json_string())

        if use_analysis:
            # SQL aggregation results are in AnalysisRecords (JSON strings)
            records = resp_obj.get("AnalysisRecords") or []
            for r in records:
                try:
                    all_results.append(json.loads(r))
                except json.JSONDecodeError:
                    all_results.append({"raw": r})
            # Analysis queries don't paginate the same way
            break
        else:
            results = resp_obj.get("Results") or []
            all_results.extend(results)

            if resp_obj.get("ListOver", True) or not resp_obj.get("Context"):
                break
            context = resp_obj["Context"]

    return all_results


def main():
    parser = argparse.ArgumentParser(description="Query Tencent Cloud CLS logs")
    parser.add_argument("--region", required=True, help="Region, e.g. ap-guangzhou")
    parser.add_argument("--topic-id", required=True, help="Log topic ID")
    parser.add_argument("--from", dest="from_time", required=True,
                        help="Start time (YYYY-MM-DD [HH:MM[:SS]])")
    parser.add_argument("--to", dest="to_time", required=True,
                        help="End time (YYYY-MM-DD [HH:MM[:SS]])")
    parser.add_argument("--query", default="*", help="Query string (default: *)")
    parser.add_argument("--limit", type=int, default=100,
                        help="Results per request, max 1000 (default: 100)")
    parser.add_argument("--sort", choices=["asc", "desc"], default="desc",
                        help="Sort order (default: desc)")
    args = parser.parse_args()

    client = build_client(args.region)
    from_ts = parse_time(args.from_time)
    to_ts = parse_time(args.to_time)

    results = query_logs(client, args.topic_id, from_ts, to_ts,
                         args.query, args.limit, args.sort)

    # Parse LogJson fields into structured objects
    for r in results:
        log_json = r.get("LogJson")
        if log_json:
            try:
                r["LogJson"] = json.loads(log_json)
            except json.JSONDecodeError:
                pass

    json.dump(results, sys.stdout, ensure_ascii=False, indent=2)
    print()


if __name__ == "__main__":
    main()
