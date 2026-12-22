/**
* Show the database activity and waiting events
*/
select coalesce(wait_event_type, 'CPU/none') as wait_type,   -- general category of the wait 
    coalesce(wait_event, '-')             as wait_event,     -- specific wait event
    state,                                                   -- process state
    count(*)                                                 -- number of processes affected by that wait_event
from pg_stat_activity                -- provides information about the active process the database is running
where datname = current_database()
    and pid <> pg_backend_pid()      -- exclude psql session processes
    and state <> 'idle'              -- ignore states where the db is waiting for a new query
group by 1, 2, 3
order by 4 desc;                     -- order by count
\watch 1                             -- repeat every one second   



/**
* List most heavy queries with:
* - their total execution time (queryExecDuration * numberOfQueryExecutions)
* - their mean execution time (total_exec_time / numberOfQueryExecutions)
* - number of rows they affected
* - first 70 chars of the query statement
*/
select pg_stat_statements_reset();                   -- run before starting k6 test

select calls,
    round(total_exec_time::numeric, 0) as total_ms,  -- sum of single execution times of a specific query
    round(mean_exec_time::numeric, 2)  as mean_ms,   -- mean execution time of a specific query
    rows,                                            -- number of rows affected by a specific query
    left(query, 70)                    as query      -- first 70 chars of a query
from pg_stat_statements
order by total_exec_time desc;



/**
* Retrieve database cache hits
*/
SELECT
    stats_reset,
    xact_commit,  -- number of committed transactions
    blks_hit,     -- number of reads from cache buffers
    blks_read,    -- number of reads from disk
    round(
        100.0 * blks_hit / nullif(blks_hit + blks_read, 0),
        2
    ) AS hit_pct  -- percentage of cache reads on total requests
FROM pg_stat_database
WHERE datname = current_database();





-- Feed query
explain (analyze, buffers) WITH feed AS MATERIALIZED (
    SELECT
        p.id,
        p.created_at
    FROM follows f
    CROSS JOIN LATERAL (
        SELECT
            p.id,
            p.created_at
        FROM posts p
        WHERE p.author = f.followee_id
        ORDER BY p.created_at DESC, p.id DESC
        LIMIT 20
    ) p
    WHERE f.follower_id = 75353
    ORDER BY p.created_at DESC, p.id DESC
    LIMIT 20
)
SELECT p.id, p.content, p.author, p.likes_count, p.comments_count
FROM feed
join posts p on p.id = feed.id
order by feed.created_at desc, feed.id desc;


-- Users with the most following activity
select f.follower_id, count(f.followee_id) as number_of_following
from follows f
group by f.follower_id
order by number_of_following desc
limit 10;

-- Users with more followers
select f.followee_id, count(f.follower_id) as number_of_followers
from follows f
group by f.followee_id
order by number_of_followers desc
limit 10;