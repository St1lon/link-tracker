import http from 'k6/http';
import { check, sleep } from 'k6';
import { Trend, Counter } from 'k6/metrics';

const getLinksDuration = new Trend('get_links_duration');
const getLinksStatus200 = new Counter('get_links_status_200');
const getLinksStatus502_504 = new Counter('get_links_status_502_504');
const getLinksStatus500 = new Counter('get_links_status_500');

const postLinksDuration = new Trend('post_links_duration');
const postLinksStatus200 = new Counter('post_links_status_200');
const postLinksStatus502_504 = new Counter('post_links_status_502_504');
const postLinksStatus500 = new Counter('post_links_status_500');

const deleteLinksDuration = new Trend('delete_links_duration');
const deleteLinksStatus200 = new Counter('delete_links_status_200');

const serverErrors = new Counter('server_errors');

export const options = {
    stages: [
        { duration: '1m', target: 20 },
        { duration: '5m', target: 20 },
    ],
    thresholds: {
        'server_errors': ['count<100'],
    }
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8081';

export default function () {
    const chatId = Math.floor(Math.random() * 1000) + 1;
    
    const params = {
        headers: {
            'Tg-Chat-Id': chatId.toString(),
            'Content-Type': 'application/json',
        },
    };

    let getRes = http.get(`${BASE_URL}/links`, params);
    
    getLinksDuration.add(getRes.timings.duration);
    if (getRes.status === 200 || getRes.status === 404 || getRes.status === 409) {
        getLinksStatus200.add(1);
    } else if (getRes.status === 502 || getRes.status === 504) {
        getLinksStatus502_504.add(1);
        serverErrors.add(1);
    } else if (getRes.status === 500) {
        getLinksStatus500.add(1);
        serverErrors.add(1);
    }

    check(getRes, {
        'GET /links статус 200, 404 или 409': (r) => r.status === 200 || r.status === 404 || r.status === 409,
    });

    if (Math.random() < 0.01) {
        if (Math.random() < 0.5) {
            const payload = JSON.stringify({
                link: `https://github.com/load-test/repo-${Math.floor(Math.random() * 100000)}`,
            });
            
            let postRes = http.post(`${BASE_URL}/links`, payload, params);
            
            postLinksDuration.add(postRes.timings.duration);
            if (postRes.status === 200 || postRes.status === 409 || postRes.status === 201) {
                postLinksStatus200.add(1);
            } else if (postRes.status === 502 || postRes.status === 504) {
                postLinksStatus502_504.add(1);
                serverErrors.add(1);
            } else if (postRes.status === 500) {
                postLinksStatus500.add(1);
                serverErrors.add(1);
            }

            check(postRes, {
                'POST /links статус 200, 201 или 409': (r) => r.status === 200 || r.status === 201 || r.status === 409,
            });
        } else {
            const deletePayload = JSON.stringify({
                link: `https://github.com/user${chatId}/repo${Math.floor(Math.random() * 100) + 1}`,
            });

            let delRes = http.request('DELETE', `${BASE_URL}/links`, deletePayload, params);

            deleteLinksDuration.add(delRes.timings.duration);
            if (delRes.status === 200 || delRes.status === 404 || delRes.status === 204) {
                deleteLinksStatus200.add(1);
            } else if (delRes.status >= 500) {
                serverErrors.add(1);
            }

            check(delRes, {
                'DELETE /links статус 200, 204 или 404': (r) => r.status === 200 || r.status === 204 || r.status === 404,
            });
        }
    }

    sleep(0.1);
}

