<br>

## Project structure

#### API endpoints

The API has 5 testable enpoints:
- **GET /** &rarr; loads a user's homepage feed: the 20 most recent posts from the people they are following;
- **GET /posts/{id}** &rarr; load post details;
- **POST /posts** &rarr; create new post;
- **POST /posts/likes** &rarr; add like to post;
- **POST /posts/comments** &rarr; add comment to post;

<br>

#### The database
The database of choice for is PostgreSQL. The tables are organized with the following structure:

<img
    src="./public/db-schema.svg"
    alt="Database schema"
    width="480"
    style="max-width: 480px; width: 100%; height: auto; display: block; margin-top: 1.5rem; margin-bottom: 1.5rem;"
/>


All tables have indexes set on the primary key; for the *likes* and *follows* tables indexes are set as ```PRIMARY KEY, btree (user_id, post_id)``` and ```PRIMARY KEY, btree (follower_id, followee_id)```. More will be added and removed as tests proceed.



