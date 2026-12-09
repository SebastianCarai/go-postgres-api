## Data seeding

Tests were on the followig dataset:

|table_name |number_of_rows |table_size |index_size |
|-----------|---------------|-----------|-----------|
|users      |50,000         |7.3 MB     |7.3 MB     |
|posts      |1,000,000      |193 MB     |43 MB      |
|follows    |10,000,000     |498 MB     |847 MB     |
|likes      |15,000,000     |747 MB     |597 MB     |
|comments   |3,000,000      |266 MB     |155 MB     |

*(index_size value contain unique constraints aswell)*

The data distribution is not linear, but, with the use of a deterministic weighted system, it reflects a more realistic and edge-casing scenario. As a result:
<div style="display:flex; flex-wrap: wrap;">
    <img
        src="./public/data-seeding/posts_per_user-frequency.png"
        alt="Database schema"
        style="display: block; min-width: 440px; max-width: 600px; width: 50%; height: auto;"
    />
    <img
        src="./public/data-seeding/likes_per_post-frequency.png"
        alt="Database schema"
        style="display: block; min-width: 440px; max-width: 600px; width: 50%; height: auto;"
    />
    <img
        src="./public/data-seeding/comments_per_post-frequency.png"
        alt="Database schema"
        style="display: block; min-width: 440px; max-width: 600px; width: 50%; height: auto;"
    />
</div>