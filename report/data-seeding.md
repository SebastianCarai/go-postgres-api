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
        src="./public/data-seeding/followers_per_user-frequency.png"
        alt="Database schema"
        style="display: block; margin-top: 1rem; min-width: 440px; max-width: 600px; width: 50%; height: auto;"
    />
    <img
        src="./public/data-seeding/following_per_user-frequency.png"
        alt="Database schema"
        style="display: block; margin-top: 1rem; min-width: 440px; max-width: 600px; width: 50%; height: auto;"
    />
    <img
        src="./public/data-seeding/posts_per_user-frequency.png"
        alt="Database schema"
        style="display: block; min-width: 440px; max-width: 600px; width: 50%; height: auto;"
    />
    <img
        src="./public/data-seeding/likes_per_post-frequency.png"
        alt="Database schema"
        style="display: block; margin-top: 1rem; min-width: 440px; max-width: 600px; width: 50%; height: auto;"
    />
    <img
        src="./public/data-seeding/comments_per_post-frequency.png"
        alt="Database schema"
        style="display: block; margin-top: 1rem; min-width: 440px; max-width: 600px; width: 50%; height: auto;"
    />
</div>
</details>

<br>

This choice has been made to reflect edge-casing scenarios that could realistically happen: few user with more followers or more accounts followed; few particularly active users who publish more posts than the average; few viral post with lots of likes and comments. Having this data distribution exposes the proposed solutions to a real testing ground, in which bottlenecks and flaws could arise.