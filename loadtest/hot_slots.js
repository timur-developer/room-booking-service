import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
    scenarios: {
        hot_path: {
            executor: 'ramping-vus',
            startVUs: 5,
            stages: [
                { duration: '30s', target: 20 },
                { duration: '1m', target: 50 },
                { duration: '1m', target: 100 },
                { duration: '30s', target: 0 },
            ],
        },
    },
    thresholds: {
        http_req_failed: ['rate<0.01'],
        http_req_duration: ['p(95)<200'],
    },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const ROOM_ID = __ENV.ROOM_ID;
const HOT_DATE = __ENV.HOT_DATE;
const USER_TOKEN = __ENV.USER_TOKEN;

export default function () {
    const res = http.get(
        `${BASE_URL}/rooms/${ROOM_ID}/slots/list?date=${HOT_DATE}`,
        {
            headers: {
                Authorization: `Bearer ${USER_TOKEN}`,
            },
        }
    );

    check(res, {
        'status is 200': (r) => r.status === 200,
        'response has slots field': (r) => r.json('slots') !== undefined,
    });

    sleep(1);
}