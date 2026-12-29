import { check, sleep } from 'k6';
import http from 'k6/http';
import { createPostBody, getRandomVal, checkSuccess } from '../modules/utils.js';
import { SharedArray } from "k6/data";
import exec from 'k6/execution';
export { handleSummary } from '../modules/summary.js';


const tokens = new SharedArray("tokens", () => {
    return JSON.parse(open("../tokens.json"))
})

const host = __ENV.HOSTNAME


export function setup() {
    const res = http.get(`${host}/test-setup`);
    const data = res.json()

    return {
        postCount: data.postCount
    };
}

/**
 * Run basic test.
 * Open feed, open post details, add likes and comments, and create new posts
*/
export default function({ postCount }){
    const userIndex = exec.vu.idInTest - 1;
    let authToken = "Bearer " + tokens[userIndex];

    const headers = {
        "Authorization": authToken,
        "Content-Type": "application/json"
    };

    // Load feed
    check(http.get(
            `${host}/`, 
            {headers, tags:{endpoint: "get_feed"}}
        ), 
        { 'feed 200': (r) => checkSuccess(r) }
    );

    sleep(getRandomVal(2, 7))

    // 70%
    if (Math.random() > .3){

        // Open post details
        check(http.get(
                `${host}/posts`, {tags:{endpoint: "get_post"}}
            ), 
            { 'posts 200': (r) => checkSuccess(r) }
        );
        const val = Math.random();

        // 20% >> like a post
        if(val > .8){
            check(
                http.post(
                    `${host}/posts/likes`,
                    JSON.stringify({post_id : getRandomVal(1, postCount)}),
                    {headers, tags:{endpoint: "add_like"}}
                ), 
                { 'likes 200': (r) => checkSuccess(r) }
            );
        }
        // 10% >> comment a post
        else if(val < .1){
            const postId = getRandomVal(1, postCount);
            check(
                http.post(
                    `${host}/posts/comments`,
                    JSON.stringify({
                        post_id : postId,
                        body: `New comment by ${userIndex} on post ${postId}`
                    }),
                    {headers, tags:{endpoint: "add_comment"}}
                ), 
                { 'comments 200': (r) => checkSuccess(r) }
            );
        }

        // 5% >> create a new post
        if(Math.random() < .05){
            check(
                http.post(
                    `${host}/posts`, 
                    JSON.stringify(createPostBody()), 
                    {headers, tags:{endpoint: "add_post"}}
                ), 
                { 'create post 200': (r) => checkSuccess(r) }
            );
        }

        sleep(getRandomVal(1, 5));
    }
}