# Data intensive API

##### Software design and data architecture
*A project by **Sebastian Carai***

### Abstract and goals

The goal is to test how many users can a REST API handle on a single 10€ server with 2 vCPUs and 8GBs of RAM. No horizontal or vertical scaling.<br>
This paper will not only show how different implementations can improve performance, but also the tradeoffs that come along with these techniques.

The project is inspired by [How many users can one server hold?](https://benchmarks.arjaythedev.com/) by [arjaythedev.com](https://www.arjaythedev.com/).

The HTTP Server is written in **Golang** , the database of choice is **PostgreSQL**, and the testing tool is **Grafana k6**.

<br>

## Project structure

The API has 5 testable enpoints:
- **GET /** &rarr; loads a user's homepage feed: the 20 most recent posts from the people they are following;
- **GET /posts/{id}** &rarr; load post details;
- **POST /posts** &rarr; create new post;
- **POST /posts/likes** &rarr; add like to post;
- **POST /posts/comments** &rarr; add comment to post;

<br>

#### The database
The database of choice is PostgreSQL. Tables are organized with the following schema:

<img
    src="report/public/db-schema.svg"
    alt="Database schema"
    width="480"
    style="max-width: 480px; display: block; margin: 1.5rem 0;"
/>


All tables have indexes set on the primary key; for the *likes* and *follows* tables indexes are set as ```PRIMARY KEY, btree (user_id, post_id)``` and ```PRIMARY KEY, btree (follower_id, followee_id)```. More will be added and removed as tests proceed.

<br>

## Data seeding

Tests were conducted on the followig dataset:

|table_name |number_of_rows |table_size |indexes_size |
|-----------|---------------|-----------|-------------|
|users      |100,000        |14 MB      |14 MB        |
|posts      |2,000,000      |208 MB     |43 MB        |
|follows    |15,000,000     |747 MB     |684 MB       |
|likes      |5,000,000      |249 MB     |232 MB       |
|comments   |1,000,000      |89 MB      |52 MB        |


The data distribution is not linear, but, with the use of a deterministic weighted system, it reflects a more realistic scenario.

<details>
<summary><strong>View metric charts and data dist</strong></summary>

<div style="display:flex; flex-wrap: wrap;">
    <img
        src="report/public/data-seeding/followers_per_user-frequency.png"
        alt="Database schema"
        style="display: block; margin-top: 1rem; min-width: 440px; max-width: 600px; width: 50%; height: auto;"
    />
    <img
        src="report/public/data-seeding/following_per_user-frequency.png"
        alt="Database schema"
        style="display: block; margin-top: 1rem; min-width: 440px; max-width: 600px; width: 50%; height: auto;"
    />
    <img
        src="report/public/data-seeding/posts_per_user-frequency.png"
        alt="Database schema"
        style="display: block; min-width: 440px; max-width: 600px; width: 50%; height: auto;"
    />
    <img
        src="report/public/data-seeding/likes_per_post-frequency.png"
        alt="Database schema"
        style="display: block; margin-top: 1rem; min-width: 440px; max-width: 600px; width: 50%; height: auto;"
    />
    <img
        src="report/public/data-seeding/comments_per_post-frequency.png"
        alt="Database schema"
        style="display: block; margin-top: 1rem; min-width: 440px; max-width: 600px; width: 50%; height: auto;"
    />
</div>
</details>

<br>

This choice has been made to reflect edge-casing scenarios that could realistically happen: few user with more followers or more accounts followed; few particularly active users who publish more posts than the average; few viral post with lots of likes and comments. Having this data distribution exposes the proposed solutions to a real testing ground, in which bottlenecks and flaws could arise.