import http from "k6/http";
import { check } from "k6";

export const options = {
  scenarios: {
    rps1000: {
      executor: "constant-arrival-rate",
      rate: 1000,          // 1000 req/s
      timeUnit: "1s",
      duration: "30s",
      preAllocatedVUs: 200,
      maxVUs: 1000,
    },
  },
  thresholds: {
    http_req_failed: ["rate<0.001"],     // <0.1% ошибок
    http_req_duration: ["p(95)<200"],    // цель p95 < 200ms
  },
};

const BASE_URL = __ENV.BASE_URL || "http://localhost:8080";
const AMOUNT = Number(__ENV.AMOUNT || "1");

export default function () {


  const url = `${BASE_URL}/api/v1/wallet`;

  const payload = JSON.stringify({
    walletId: "de230c60-86aa-4ce8-855a-7ce55383583e",
    amount: AMOUNT,
    operationType: "WITHDRAW",
  });

  const res = http.post(url, payload, {
    headers: { "Content-Type": "application/json" },
    timeout: "5s",
  });

  check(res, {
    "status is success": (r) => r.status === 200 || r.status === 201,
    "no 5xx": (r) => r.status < 500,
  });
}