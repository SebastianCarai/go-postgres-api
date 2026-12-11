# Data intensive API

##### Software design and data architecture
*A project by **Sebastian Carai***

<br>

#### Abstract and goals

The goal is to test how many users can a REST API handle on a single 10€ server with 2 vCPUs and 8GBs of RAM. No horizontal or vertical scaling.<br>
This paper will not only show how different implementations can improve performance, but also the tradeoffs that come along with these techniques.

The project is inspired by [How many users can one server hold?](https://benchmarks.arjaythedev.com/) by [arjaythedev.com](https://www.arjaythedev.com/).

The HTTP Server is written in **Golang** , the database of choice is **PostgreSQL**, and the testing tool is **Grafana k6**.
<br>


@import "api-structure.md"
@import "data-seeding.md"


