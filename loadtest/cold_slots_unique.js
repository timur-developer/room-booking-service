import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
    scenarios: {
        fallback_path: {
            executor: 'ramping-vus',
            startVUs: 1,
            stages: [
                { duration: '20s', target: 5 },
                { duration: '40s', target: 10 },
                { duration: '20s', target: 0 },
            ],
        },
    },
    thresholds: {
        http_req_failed: ['rate<0.01'],
    },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const ROOM_ID = __ENV.ROOM_ID;
const USER_TOKEN = __ENV.USER_TOKEN;
const BASE_OFFSET_DAYS = Number(__ENV.BASE_OFFSET_DAYS || '30');

function formatDate(date) {
    return date.toISOString().slice(0, 10);
}

export default function () {
    const now = new Date();
    const uniqueOffset = BASE_OFFSET_DAYS + __VU * 1000 + __ITER;
    const targetDate = new Date(now.getTime() + uniqueOffset * 24 * 60 * 60 * 1000);
    const dateStr = formatDate(targetDate);

    const res = http.get(
        `${BASE_URL}/rooms/${ROOM_ID}/slots/list?date=${dateStr}`,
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