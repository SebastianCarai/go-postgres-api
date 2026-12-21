import { check } from 'k6';
import http from 'k6/http';
import exec from 'k6/execution';

export const options = {
    scenarios: {
        generate_tokens: {
            executor: 'shared-iterations',
            vus: 1,
            iterations: 16476,
            maxDuration: '200m'
        }
    },
    thresholds: {
        checks: ['rate==1'],
        http_req_failed: ['rate==0']
    }
};

const password = "!admin1234";
const offset = 83524;

export default function() {

    const userId = exec.scenario.iterationInTest + 1 + offset;
    const email = `email-${userId}@example.com`;

    const res = http.post(
        "http://129.121.194.92:8080/auth/login?type=token-generation",
        JSON.stringify({
            email: email,
            password: password
        }),
        {
            headers: {
                "Content-Type": "application/json"
            }
        }
    );

    const success = check(res, {
        'token generated': (r) => r.status === 200 && r.body.length > 0
    });

    if (!success) {
        exec.test.abort(
            `Token generation failed for user ${userId}: ${res.status}`
        );
    }else{
        console.log(res.body);
    }
}


// scp seba@129.121.194.92:/home/seba/apps/data-intensive-api/tests/tests/tokens.json /Users/sebastiancarai/Desktop/Programming/go-postgres-api/tests/tests