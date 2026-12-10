import logging
import time
import asyncio
from psql import DatabaseManager, retry_on_db_error

logger = logging.getLogger(__name__)

# Recomputes IDF for every word in one statement.
IDF_UPDATE_SQL = """
    WITH corpus AS (
        SELECT GREATEST(COUNT(*), 1)::numeric AS n
        FROM pages
    ),
    doc_freq AS (
        SELECT word_id, COUNT(DISTINCT page_id) AS df
        FROM page_word
        GROUP BY word_id
    )
    UPDATE words
    SET idf = LOG(GREATEST(
        (SELECT n FROM corpus) / GREATEST(df.df, 1),
        1
    ))
    FROM doc_freq df
    WHERE words.id = df.word_id
"""

# PageRank runs in PL/pgSQL: each pass uses the previous pass's scores.
PAGERANK_UPDATE_SQL = "SELECT update_page_rank(%s, %s);"


class RankingCalculator:
    def __init__(self, db_manager: DatabaseManager):
        self.db_manager = db_manager

    async def _run(
        self, sql: str, params: tuple | None = None, label: str = "ranking", unit: str = "rows"
    ) -> int:
        start_time = time.time()
        logger.info(f"Starting {label} calculation...")
        async with self.db_manager.get_connection() as conn:
            try:
                async with conn.cursor() as cursor:
                    await cursor.execute(sql, params)
                    affected_rows = cursor.rowcount
                await conn.commit()
                logger.info(
                    f"{label} updated for {affected_rows} {unit} in {time.time() - start_time:.2f}s"
                )
                return affected_rows
            except Exception:
                logger.exception(f"{label} calculation failed")
                await conn.rollback()
                raise

    @retry_on_db_error(max_retries=3, delay=1.0, backoff=2.0)
    async def compute_idf(self) -> int:
        return await self._run(IDF_UPDATE_SQL, label="IDF", unit="words")

    @retry_on_db_error(max_retries=3, delay=1.0, backoff=2.0)
    async def update_pagerank(
        self, iterations: int = 20, damping_factor: float = 0.85
    ) -> int:
        return await self._run(
            PAGERANK_UPDATE_SQL, (iterations, damping_factor), "PageRank", "pages"
        )

    async def run_pipeline(
        self, iterations: int = 20, damping_factor: float = 0.85
    ) -> None:
        logger.info("Executing full ranking pipeline (IDF + PageRank)...")
        async with asyncio.TaskGroup() as group:
            group.create_task(self.compute_idf())
            group.create_task(
                self.update_pagerank(
                    iterations=iterations, damping_factor=damping_factor
                )
            )
        logger.info("Ranking pipeline execution completed.")
