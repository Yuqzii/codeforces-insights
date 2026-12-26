# Codeforces Insights
Website for displaying analytics and providing insights into your Codeforces profile.\
Visit it at https://cf-insights.org.


## Feature Highlights
### Analytics Dashboard
The dashboard is split into four parts:
- general user info,
- rating distribution of solved problems,
- tag distribution of solved problems,
- and a chart over rating history.

The data for the abovementioned charts is from the [Codeforces API](https://codeforces.com/apiHelp).


### Performance Calculation
Performance calculation for the entire history of the user, displayed over the rating history chart.\
This uses the standard elo rating system to calculate the probability of one rating achieving a higher rank in a contest than another.\
It also utilizes Goroutines in a master-worker pattern for concurrent computation.\
For more details see the [performance documentation](docs/performance.md).


### Problem Recommendation
Practice problem recommendations based on the first problem the user did not solve in recent contests.\
This is done by representing each problem as a vector of its tags.
Then we can take the vector sum of the recent unsolved problems, and find other problems with vectors similar to this.\
For more details see the [recommendation documentation](docs/recommend.md).


## Tech Stack
### Backend
![Go](https://img.shields.io/badge/go-%2300ADD8.svg?style=for-the-badge&logo=go&logoColor=white)
![Postgres](https://img.shields.io/badge/postgres-%23316192.svg?style=for-the-badge&logo=postgresql&logoColor=white)

Go for its high performance concurrency without sacrificing development speed.

PostgreSQL is primarily used as a local data store for caching Codeforces data to avoid waiting for their API.\
SQLite would probably be a great fit for this as well.


### Frontend
![JavaScript](https://img.shields.io/badge/javascript-%23323330.svg?style=for-the-badge&logo=javascript&logoColor=%23F7DF1E)
![CSS](https://img.shields.io/badge/css-%23663399.svg?style=for-the-badge&logo=css&logoColor=white)
![HTML5](https://img.shields.io/badge/html5-%23E34F26.svg?style=for-the-badge&logo=html5&logoColor=white)

To keep things fast and lean, also can't go wrong with the basics.


### Deployment
![Docker](https://img.shields.io/badge/docker-%230db7ed.svg?style=for-the-badge&logo=docker&logoColor=white)
![Vite](https://img.shields.io/badge/vite-%23646CFF.svg?style=for-the-badge&logo=vite&logoColor=white)
![Cloudflare](https://img.shields.io/badge/Cloudflare-F38020?style=for-the-badge&logo=Cloudflare&logoColor=white)

Docker is (very surprisingly) used for containerization and deploying the backend.
The different images should be listed under "packages" on GitHub and are automatically updated when the main branch is pushed to.
Chose Docker due to its simplicity when deploying, and Kubernetes would likely be overkill for this project.

Vite is used for the dev server, bundling, and minimization.

The frontend is hosted on Cloudflare Pages, which also automatically redeploys on pushes to main.

## Dev Environment
### Docker
This project uses Docker and Docker Compose for containerization and container orchestration.\
If you want to install for use with a CLI you need to follow these instructions:
- [Docker Engine](https://docs.docker.com/engine/install) (this also shows how to install the Docker CLI).
- [Docker Compose](https://docs.docker.com/compose/install/linux/)

If you prefer a GUI you can install Docker Desktop instead. Here are the [official instructions](https://docs.docker.com/desktop/setup/install/linux/).

> [!NOTE]
> Docker only runs natively on Linux. If you are on Windows I recommend using WSL2. [Installation docs](https://learn.microsoft.com/en-us/windows/wsl/install).\
> You can also use Docker Desktop, which should set this up automatically. (Haven't tested this).


### Environment Variables
To make the PostgreSQL database work, you need to create a `.env` file with these variables:
- `POSTGRES_DB`, the name of the database.
- `POSTGRES_USER`, the name of the database user.
- `POSTGRES_PASSWORD`, the password to the user.

It does not matter what these are for the dev environment, but they must be set.

If you wish to run the frontend in addition to the server, you must enable the `frontend` compose profile.\
This can be done by adding `COMPOSE_PROFILES=frontend` to `.env`.

#### Login
Logging in with Codeforces is optional, and is disabled if any of these variables are missing:
- `CF_OAUTH_CLIENT_ID` and `CF_OAUTH_CLIENT_SECRET`, from an OAuth app created in the Codeforces API settings.
- `CF_OAUTH_REDIRECT_URI`, must exactly match a redirect URI of the OAuth app.\
Use `https://localhost/api/auth/callback` for the dev environment.
- `FRONTEND_URL`, where to send users after logging in. Use `https://localhost` for the dev environment.


### Running Services
For running the site locally use the provided `Makefile`.\
To build and start the containers normally:
```
make
```
and to stop them:
```
make stop
```
It is intended to visit the site locally through Nginx on port 443, for HTTP/2 with support for request cancellation.\
Hot reload is also automatically configured with Vite, which watches for changes and updates the page.

> [!NOTE]
> The Nginx container uses self-signed SSL certificates which will likely cause your browser to warn you about entering the site.\
> You can ignore this warning by clicking "Advanced" and then "Continue"/"Proceed" (or something similar depending on what browser you use).

When the Nginx container has started visit `https://localhost`.


### Fetcher
The job of the fetcher is to fetch and store Codeforces data in a database to avoid waiting for the Codeforces API when requests are made.\
It is mainly used as a cron job on the server, but is also useful for fetching data for local development.\
To run this you can use the `Makefile` with arguments depending on what you want to fetch.\
To fetch all data run:
```
make fetch ARGS="-contests -problems"
```

#### Contests
- `-contests` to enable contest fetching.
- `-maxContestAge` contests older than this will be re-fetched. Example: `-maxContestAge=24h` to fetch all problems older than 24 hours.
- `-maxContestUpdates` to set maximum amount of contest fetches.\
This takes priority over `-maxContestAge`. Example: `-maxContestUpdates=100`.

The fetcher finds all available Codeforces contests that are not currently stored in the database and fetches them.\
This drastically speeds up performance calculations, as the server does not have to wait on the Codeforces API.\
However, this is not mandatory, and the server figures out whether to use stored contests or fetch live from Codeforces on its own.

#### Problems
- `-problems` to enable problem fetching.

The fetcher finds all Codeforces problems with at least one tag and stores them in the database.\
This is used for recommending problems, and is required for it to work, unlike the contests.

> [!NOTE]
> The fetcher only stores problems of contests that already exist in the DB.

