
-- Optional sample data for MovieTrack (MySQL)

-- Insert sample genres
INSERT IGNORE INTO genres (name) VALUES
    ('Action'),
    ('Sci-Fi'),
    ('Drama'),
    ('Thriller'),
    ('Comedy'),
    ('Animation'),
    ('Mystery');

-- Insert sample titles only if they do not already exist
INSERT INTO titles (title, type, release_year, total_episodes)
SELECT sample.title, sample.type, sample.release_year, sample.total_episodes
FROM (
    SELECT 'Inception' AS title, 'movie' AS type, 2010 AS release_year, 1 AS total_episodes
    UNION ALL
    SELECT 'Breaking Bad', 'series', 2008, 62
    UNION ALL
    SELECT 'Spirited Away', 'movie', 2001, 1
    UNION ALL
    SELECT 'Dark', 'series', 2017, 26
) AS sample
WHERE NOT EXISTS (
    SELECT 1
    FROM titles t
    WHERE t.title = sample.title
      AND t.type = sample.type
      AND t.release_year = sample.release_year
);


-- Insert title-genre relationships
INSERT IGNORE INTO title_genres (title_id, genre_id)
SELECT t.id, g.id
FROM titles t
JOIN genres g ON
    (t.title = 'Inception'
     AND t.type = 'movie'
     AND t.release_year = 2010
     AND g.name IN ('Action', 'Sci-Fi', 'Thriller'))

    OR

    (t.title = 'Breaking Bad'
     AND t.type = 'series'
     AND t.release_year = 2008
     AND g.name IN ('Drama', 'Thriller'))

    OR

    (t.title = 'Spirited Away'
     AND t.type = 'movie'
     AND t.release_year = 2001
     AND g.name IN ('Animation', 'Drama'))

    OR

    (t.title = 'Dark'
     AND t.type = 'series'
     AND t.release_year = 2017
     AND g.name IN ('Sci-Fi', 'Mystery', 'Drama'));
