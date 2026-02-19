create table
    weather_datas (
        id serial primary key,
        city varchar(100),
        temprature float,
        weather_desc text,
        collected_at timestamp
    );