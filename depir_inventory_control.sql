--
-- PostgreSQL database dump
--

-- Dumped from database version 15.4
-- Dumped by pg_dump version 16.0 (Ubuntu 16.0-1.pgdg22.04+1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: megaplan; Type: DATABASE; Schema: -; Owner: app
--

CREATE DATABASE megaplan WITH TEMPLATE = template0 ENCODING = 'UTF8' LOCALE_PROVIDER = libc LC_COLLATE = 'C' LC_CTYPE = 'C.UTF-8';


ALTER DATABASE megaplan OWNER TO app;

\connect megaplan

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: depir_inventory_control; Type: SCHEMA; Schema: -; Owner: app_depir_inventory_control
--

CREATE SCHEMA depir_inventory_control;


ALTER SCHEMA depir_inventory_control OWNER TO app_depir_inventory_control;

--
-- Name: select_request(integer); Type: FUNCTION; Schema: depir_inventory_control; Owner: postgres
--

CREATE FUNCTION depir_inventory_control.select_request(rid integer) RETURNS TABLE(id integer, customer json, creator json, mob_number text, office_number text, status jsonb, executor json, postponed date, deposition_reason text, refused boolean, refused_reason text, customer_comment text, executor_comment text, additional_items jsonb, warehouse_items jsonb, journal jsonb, executor_mob_number text, issued_comment text, return_comment text, last_action timestamp with time zone)
    LANGUAGE sql
    AS $$
SELECT
    r.id
    , row_to_json(cu.*) AS customer
    , row_to_json(cr.*) AS creator
    , r.mob_number
    , r.office_number
    , jsonb_build_object(
        'id'
        , s2.id
        , 'label'
        , s2.label
    ) AS status
    ,
        CASE
        WHEN r.executor_id IS NOT NULL THEN row_to_json(eu.*)
        ELSE NULL::json
    END AS executor
    , r.postponed
    , r.deposition_reason
    , r.refused
    , r.refused_reason
    , r.customer_comment
    , r.executor_comment
    , r.additional_items
    , COALESCE(
        ris.warehouse_items
        , '[]'::jsonb
    ) AS warehouse_items
    , COALESCE(
        jj.jrows
        , '[]'::jsonb
    ) AS journal
    , r.executor_mob_number
    , r.issued_comment
    , r.return_comment
    , r.last_action
FROM
    depir_inventory_control.requests r
LEFT JOIN LATERAL (
        SELECT
            jsonb_agg(
                jsonb_build_object(
                    'id'
                    , ri.item_id
                    , 'label'
                    , wi.label
                    , 'quantity'
                    , ri.quantity
                    , 'unit'
                    , wi.m_unit
                    , 'issued'
                    , ri.issued
                    , 'quantity_issued'
                    , ri.quantity_issued
                    , 'remains'
                    , wi.remains
                    , 'photo_b64'
                    , concat(
                        'files/image/'
                        , wi.file_uuid::TEXT
                        , '.jpeg'
                    )
                    , 'quantity_reserve'
                    , res.quantity_reserve 
                )
            ) AS warehouse_items
        FROM
            depir_inventory_control.requests_items ri
        JOIN depir_inventory_control.warehouse_items wi ON
            wi.id = ri.item_id
        LEFT JOIN depir_inventory_control.reserves AS res ON
            res.item_id = wi.id
        WHERE
            ri.request_id = r.id
    ) ris ON
    TRUE
JOIN LATERAL (
        SELECT
            jsonb_agg(json_j.jrow) AS jrows
        FROM
            (
                SELECT
                    jsonb_build_object(
                        'status'
                        , jsonb_build_object(
                            'id'
                            , s.id
                            , 'label'
                            , s.label
                        )
                        , 'changed'
                        , j.changed
                        , 'user'
                        , jsonb_build_object(
                            'id'
                            , up.userid
                            , 'shortname'
                            , up.shortname
                        )
                    ) AS jrow
                FROM
                    depir_inventory_control.journal j
                JOIN depir_inventory_control.statuses s ON
                    s.id = j.status_id
                LEFT JOIN user_profiles up ON
                    up.userid = j.user_id
                WHERE
                    j.request_id = r.id
                ORDER BY
                    j.changed
            ) json_j
    ) jj ON
    TRUE
JOIN depir_inventory_control.statuses s2 ON
    s2.id = r.status_id
JOIN LATERAL (
        SELECT
            select_user_profile_json_v2.id
            , select_user_profile_json_v2.fio
            , select_user_profile_json_v2.shortname
            , select_user_profile_json_v2.avatar
        FROM
            select_user_profile_json_v2(r.customer_id) select_user_profile_json_v2(
                id
                , fio
                , shortname
                , avatar
            )
    ) cu ON
    TRUE
LEFT JOIN LATERAL (
        SELECT
            select_user_profile_json_v2.id
            , select_user_profile_json_v2.fio
            , select_user_profile_json_v2.shortname
            , select_user_profile_json_v2.avatar
        FROM
            select_user_profile_json_v2(r.executor_id) select_user_profile_json_v2(
                id
                , fio
                , shortname
                , avatar
            )
    ) eu ON
    TRUE
LEFT JOIN LATERAL (
       SELECT
           select_user_profile_json_v2.id
           , select_user_profile_json_v2.fio
           , select_user_profile_json_v2.shortname
           , select_user_profile_json_v2.avatar
        FROM
           select_user_profile_json_v2(r.creator_id) select_user_profile_json_v2(
               id
               , fio
               , shortname
               , avatar
           )
   ) cr ON
    TRUE
WHERE
    r.id = rid;
$$;


ALTER FUNCTION depir_inventory_control.select_request(rid integer) OWNER TO postgres;

--
-- Name: select_request_v2(integer); Type: FUNCTION; Schema: depir_inventory_control; Owner: app_depir_inventory_control
--

CREATE FUNCTION depir_inventory_control.select_request_v2(rid integer) RETURNS TABLE(id integer, customer json, mob_number text, office_number text, status jsonb, executor json, postponed date, deposition_reason text, refused boolean, refused_reason text, customer_comment text, executor_comment text, additional_items jsonb, warehouse_items jsonb, journal jsonb, executor_mob_number text, issued_comment text, return_comment text, last_action timestamp with time zone)
    LANGUAGE sql
    AS $$
SELECT
    r.id
    , row_to_json(cu.*) AS customer
    , r.mob_number
    , r.office_number
    , jsonb_build_object(
        'id'
        , s2.id
        , 'label'
        , s2.label
    ) AS status
    ,
        CASE
        WHEN r.executor_id IS NOT NULL THEN row_to_json(eu.*)
        ELSE NULL::json
    END AS executor
    , r.postponed
    , r.deposition_reason
    , r.refused
    , r.refused_reason
    , r.customer_comment
    , r.executor_comment
    , r.additional_items
    , COALESCE(
        ris.warehouse_items
        , '[]'::jsonb
    ) AS warehouse_items
    , COALESCE(
        jj.jrows
        , '[]'::jsonb
    ) AS journal
    , r.executor_mob_number
    , r.issued_comment
    , r.return_comment
    , r.last_action
FROM
    depir_inventory_control.requests r
LEFT JOIN LATERAL (
        SELECT
            jsonb_agg(
                jsonb_build_object(
                    'id'
                    , ri.item_id
                    , 'label'
                    , wi.label
                    , 'quantity'
                    , ri.quantity
                    , 'unit'
                    , wi.m_unit
                    , 'issued'
                    , ri.issued
                    , 'quantity_issued'
                    , ri.quantity_issued
                    , 'remains'
                    , wi.remains
                    , 'photo_b64'
                    , concat(
                        'files/image/'
                        , wi.file_uuid::TEXT
                        , '.jpeg'
                    )
                    , 'quantity_reserve'
                    , res.quantity_reserve 
                )
            ) AS warehouse_items
        FROM
            depir_inventory_control.requests_items ri
        JOIN depir_inventory_control.warehouse_items wi ON
            wi.id = ri.item_id
        LEFT JOIN depir_inventory_control.reserves AS res ON
            res.item_id = wi.id
        WHERE
            ri.request_id = r.id
    ) ris ON
    TRUE
JOIN LATERAL (
        SELECT
            jsonb_agg(json_j.jrow) AS jrows
        FROM
            (
                SELECT
                    jsonb_build_object(
                        'status'
                        , jsonb_build_object(
                            'id'
                            , s.id
                            , 'label'
                            , s.label
                        )
                        , 'changed'
                        , j.changed
                        , 'user'
                        , jsonb_build_object(
                            'id'
                            , up.userid
                            , 'shortname'
                            , up.shortname
                        )
                    ) AS jrow
                FROM
                    depir_inventory_control.journal j
                JOIN depir_inventory_control.statuses s ON
                    s.id = j.status_id
                LEFT JOIN user_profiles up ON
                    up.userid = j.user_id
                WHERE
                    j.request_id = r.id
                ORDER BY
                    j.changed
            ) json_j
    ) jj ON
    TRUE
JOIN depir_inventory_control.statuses s2 ON
    s2.id = r.status_id
JOIN LATERAL (
        SELECT
            select_user_profile_json_v2.id
            , select_user_profile_json_v2.fio
            , select_user_profile_json_v2.shortname
            , select_user_profile_json_v2.avatar
        FROM
            select_user_profile_json_v2(r.customer_id) select_user_profile_json_v2(
                id
                , fio
                , shortname
                , avatar
            )
    ) cu ON
    TRUE
LEFT JOIN LATERAL (
        SELECT
            select_user_profile_json_v2.id
            , select_user_profile_json_v2.fio
            , select_user_profile_json_v2.shortname
            , select_user_profile_json_v2.avatar
        FROM
            select_user_profile_json_v2(r.executor_id) select_user_profile_json_v2(
                id
                , fio
                , shortname
                , avatar
            )
    ) eu ON
    TRUE
WHERE
    r.id = rid
$$;


ALTER FUNCTION depir_inventory_control.select_request_v2(rid integer) OWNER TO app_depir_inventory_control;

--
-- Name: trigger_issuing_request(); Type: FUNCTION; Schema: depir_inventory_control; Owner: postgres
--

CREATE FUNCTION depir_inventory_control.trigger_issuing_request() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    -- Переводим в статус "выдано" - списываем с остатка
    IF OLD.status_id != 6 AND NEW.status_id = 6 THEN
        INSERT INTO depir_inventory_control.journal_warehouse 
        (
            item_id
            , quantity_before
            , quantity_after
            , event_user_id
            , event_type
        ) 
        SELECT
            wi.id AS item_id
            , wi.remains AS quantity_before
            , wi.remains - ri.quantity_issued AS quantity_after
            , COALESCE(NEW.executor_id, 0) AS executor_id
            , 'auto' AS event_type
        FROM
            depir_inventory_control.requests_items AS ri
        INNER JOIN depir_inventory_control.warehouse_items wi ON
            ri.item_id = wi.id
        WHERE
            ri.request_id = NEW.id
            AND ri.issued;
        UPDATE
            depir_inventory_control.warehouse_items
        SET
            remains = remains-ris.quantity_issued
        FROM
            (
                SELECT
                    ri.item_id
                    , ri.quantity_issued
                FROM
                    depir_inventory_control.requests_items AS ri
                WHERE
                    ri.request_id = NEW.id
                    AND ri.issued
                    AND ri.quantity_issued > 0
            ) AS ris
        WHERE
            warehouse_items.id = ris.item_id;
    END IF;
    -- Возврат в работу - возвращаем в остаток
    IF OLD.status_id = 6 AND NEW.status_id != 6 THEN 
        INSERT INTO depir_inventory_control.journal_warehouse 
        (
            item_id
            , quantity_before
            , quantity_after
            , event_user_id
            , event_type
        ) 
        SELECT
            wi.id AS item_id
            , wi.remains AS quantity_before
            , wi.remains + ri.quantity_issued AS quantity_after
            , COALESCE(NEW.executor_id, 0) AS executor_id
            , 'auto' AS event_type
        FROM
            depir_inventory_control.requests_items AS ri
        INNER JOIN depir_inventory_control.warehouse_items wi ON
            ri.item_id = wi.id
        WHERE
            ri.request_id = NEW.id
            AND ri.issued;
        UPDATE
            depir_inventory_control.warehouse_items
        SET
            remains = remains+ris.quantity_issued
        FROM
            (
                SELECT
                    ri.item_id
                    , ri.quantity_issued
                FROM
                    depir_inventory_control.requests_items AS ri
                WHERE
                    ri.request_id = NEW.id
                    AND ri.issued
                    AND ri.quantity_issued > 0
            ) AS ris
        WHERE
            warehouse_items.id = ris.item_id;
    END IF;
    RETURN NEW;
END 
$$;


ALTER FUNCTION depir_inventory_control.trigger_issuing_request() OWNER TO postgres;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: requests; Type: TABLE; Schema: depir_inventory_control; Owner: postgres
--

CREATE TABLE depir_inventory_control.requests (
    id integer NOT NULL,
    customer_id integer NOT NULL,
    mob_number text,
    office_number text,
    status_id integer DEFAULT 1 NOT NULL,
    executor_id integer,
    postponed date,
    deposition_reason text,
    refused boolean DEFAULT false NOT NULL,
    refused_reason text,
    customer_comment text,
    executor_comment text,
    created timestamp with time zone DEFAULT now() NOT NULL,
    additional_items jsonb DEFAULT '[]'::jsonb NOT NULL,
    executor_mob_number text DEFAULT ''::text NOT NULL,
    issued_comment text DEFAULT ''::text NOT NULL,
    return_comment text DEFAULT ''::text NOT NULL,
    last_action timestamp with time zone DEFAULT now() NOT NULL,
    creator_id integer
);


ALTER TABLE depir_inventory_control.requests OWNER TO postgres;

--
-- Name: requests_items; Type: TABLE; Schema: depir_inventory_control; Owner: postgres
--

CREATE TABLE depir_inventory_control.requests_items (
    request_id integer NOT NULL,
    item_id integer NOT NULL,
    quantity integer DEFAULT 0 NOT NULL,
    issued boolean DEFAULT false NOT NULL,
    quantity_issued integer DEFAULT 0 NOT NULL
);


ALTER TABLE depir_inventory_control.requests_items OWNER TO postgres;

--
-- Name: COLUMN requests_items.request_id; Type: COMMENT; Schema: depir_inventory_control; Owner: postgres
--

COMMENT ON COLUMN depir_inventory_control.requests_items.request_id IS 'id заявки';


--
-- Name: COLUMN requests_items.item_id; Type: COMMENT; Schema: depir_inventory_control; Owner: postgres
--

COMMENT ON COLUMN depir_inventory_control.requests_items.item_id IS 'id предмета';


--
-- Name: COLUMN requests_items.quantity; Type: COMMENT; Schema: depir_inventory_control; Owner: postgres
--

COMMENT ON COLUMN depir_inventory_control.requests_items.quantity IS 'количество';


--
-- Name: COLUMN requests_items.issued; Type: COMMENT; Schema: depir_inventory_control; Owner: postgres
--

COMMENT ON COLUMN depir_inventory_control.requests_items.issued IS 'выдано';


--
-- Name: warehouse_items; Type: TABLE; Schema: depir_inventory_control; Owner: postgres
--

CREATE TABLE depir_inventory_control.warehouse_items (
    id integer NOT NULL,
    label text NOT NULL,
    m_unit text NOT NULL,
    deleted boolean DEFAULT false NOT NULL,
    photo_64 text DEFAULT ''::text NOT NULL,
    last_modified timestamp with time zone DEFAULT now() NOT NULL,
    file_uuid uuid,
    remains integer DEFAULT 0 NOT NULL,
    remains_limits jsonb DEFAULT '{"low": 0, "high": 0}'::jsonb NOT NULL
);


ALTER TABLE depir_inventory_control.warehouse_items OWNER TO postgres;

--
-- Name: COLUMN warehouse_items.photo_64; Type: COMMENT; Schema: depir_inventory_control; Owner: postgres
--

COMMENT ON COLUMN depir_inventory_control.warehouse_items.photo_64 IS 'фотография товара в base64';


--
-- Name: COLUMN warehouse_items.remains; Type: COMMENT; Schema: depir_inventory_control; Owner: postgres
--

COMMENT ON COLUMN depir_inventory_control.warehouse_items.remains IS 'Остаток предметов';


--
-- Name: issuance_reports; Type: VIEW; Schema: depir_inventory_control; Owner: postgres
--

CREATE VIEW depir_inventory_control.issuance_reports AS
 SELECT r.id,
    to_char(((r.created)::date)::timestamp with time zone, 'DD.MM.YYYY'::text) AS created,
    up.shortname AS customer,
    up.fio AS customer_fullname,
    r.mob_number AS tlf,
    r.office_number,
    COALESCE(concat_ws(cont.directorate, cont.department), (up.department)::text) AS department,
    r.customer_comment,
    up2.shortname AS executor,
    ri.items
   FROM ((((depir_inventory_control.requests r
     JOIN public.user_profiles up ON ((up.userid = r.customer_id)))
     JOIN public.user_profiles up2 ON ((up2.userid = r.executor_id)))
     LEFT JOIN LATERAL ( SELECT (pd.contact ->> 'department'::text) AS department,
            (pd.contact ->> 'directorate'::text) AS directorate
           FROM phonebook.phonebooks_data pd
          WHERE ((pd.contact ->> 'fio'::text) ~~* up.fio)
         LIMIT 1) cont ON (true))
     JOIN LATERAL ( SELECT json_agg(jsonb_build_object('label', wi.label, 'quantity_issued', ri_1.quantity_issued, 'unit', wi.m_unit)) AS items
           FROM (depir_inventory_control.requests_items ri_1
             JOIN depir_inventory_control.warehouse_items wi ON ((wi.id = ri_1.item_id)))
          WHERE ((ri_1.request_id = r.id) AND ri_1.issued AND (ri_1.quantity_issued > 0))) ri ON (true))
  WHERE (r.status_id = 6);


ALTER VIEW depir_inventory_control.issuance_reports OWNER TO postgres;

--
-- Name: journal; Type: TABLE; Schema: depir_inventory_control; Owner: postgres
--

CREATE TABLE depir_inventory_control.journal (
    request_id integer NOT NULL,
    status_id integer NOT NULL,
    user_id integer NOT NULL,
    changed timestamp with time zone DEFAULT now() NOT NULL,
    is_notified boolean DEFAULT false NOT NULL
);


ALTER TABLE depir_inventory_control.journal OWNER TO postgres;

--
-- Name: journal_warehouse; Type: TABLE; Schema: depir_inventory_control; Owner: postgres
--

CREATE TABLE depir_inventory_control.journal_warehouse (
    event_time timestamp with time zone DEFAULT now() NOT NULL,
    item_id integer NOT NULL,
    quantity_before integer NOT NULL,
    quantity_after integer NOT NULL,
    event_user_id integer NOT NULL,
    event_type text NOT NULL,
    event_id uuid DEFAULT public.uuid_generate_v4() NOT NULL
);


ALTER TABLE depir_inventory_control.journal_warehouse OWNER TO postgres;

--
-- Name: requests_id_seq; Type: SEQUENCE; Schema: depir_inventory_control; Owner: postgres
--

CREATE SEQUENCE depir_inventory_control.requests_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE depir_inventory_control.requests_id_seq OWNER TO postgres;

--
-- Name: requests_id_seq; Type: SEQUENCE OWNED BY; Schema: depir_inventory_control; Owner: postgres
--

ALTER SEQUENCE depir_inventory_control.requests_id_seq OWNED BY depir_inventory_control.requests.id;


--
-- Name: statuses; Type: TABLE; Schema: depir_inventory_control; Owner: postgres
--

CREATE TABLE depir_inventory_control.statuses (
    id integer NOT NULL,
    label text NOT NULL
);


ALTER TABLE depir_inventory_control.statuses OWNER TO postgres;

--
-- Name: requests_view; Type: VIEW; Schema: depir_inventory_control; Owner: app_depir_inventory_control
--

CREATE VIEW depir_inventory_control.requests_view AS
 SELECT r.id,
    row_to_json(cu.*) AS customer,
    r.mob_number,
    r.office_number,
    jsonb_build_object('id', s2.id, 'label', s2.label) AS status,
        CASE
            WHEN (r.executor_id IS NOT NULL) THEN row_to_json(eu.*)
            ELSE NULL::json
        END AS executor,
    r.postponed,
    r.deposition_reason,
    r.refused,
    r.refused_reason,
    r.customer_comment,
    r.executor_comment,
    r.additional_items,
    COALESCE(ris.warehouse_items, '[]'::jsonb) AS warehouse_items,
    COALESCE(jj.jrows, '[]'::jsonb) AS journal,
    r.executor_mob_number,
    r.issued_comment,
    r.return_comment,
    r.last_action
   FROM (((((depir_inventory_control.requests r
     LEFT JOIN LATERAL ( SELECT jsonb_agg(jsonb_build_object('id', ri.item_id, 'label', wi.label, 'quantity', ri.quantity, 'unit', wi.m_unit, 'issued', ri.issued, 'photo_b64', '')) AS warehouse_items
           FROM (depir_inventory_control.requests_items ri
             JOIN depir_inventory_control.warehouse_items wi ON ((wi.id = ri.item_id)))
          WHERE (ri.request_id = r.id)) ris ON (true))
     JOIN LATERAL ( SELECT jsonb_agg(json_j.jrow) AS jrows
           FROM ( SELECT jsonb_build_object('status', jsonb_build_object('id', s.id, 'label', s.label), 'changed', j.changed, 'user', jsonb_build_object('id', up.userid, 'shortname', up.shortname)) AS jrow
                   FROM ((depir_inventory_control.journal j
                     JOIN depir_inventory_control.statuses s ON ((s.id = j.status_id)))
                     LEFT JOIN public.user_profiles up ON ((up.userid = j.user_id)))
                  WHERE (j.request_id = r.id)
                  ORDER BY j.changed) json_j) jj ON (true))
     JOIN depir_inventory_control.statuses s2 ON ((s2.id = r.status_id)))
     JOIN LATERAL ( SELECT select_user_profile_json_v2.id,
            select_user_profile_json_v2.fio,
            select_user_profile_json_v2.shortname,
            select_user_profile_json_v2.avatar
           FROM public.select_user_profile_json_v2(r.customer_id) select_user_profile_json_v2(id, fio, shortname, avatar)) cu ON (true))
     LEFT JOIN LATERAL ( SELECT select_user_profile_json_v2.id,
            select_user_profile_json_v2.fio,
            select_user_profile_json_v2.shortname,
            select_user_profile_json_v2.avatar
           FROM public.select_user_profile_json_v2(r.executor_id) select_user_profile_json_v2(id, fio, shortname, avatar)) eu ON (true))
  ORDER BY r.last_action DESC;


ALTER VIEW depir_inventory_control.requests_view OWNER TO app_depir_inventory_control;

--
-- Name: reserves; Type: VIEW; Schema: depir_inventory_control; Owner: postgres
--

CREATE VIEW depir_inventory_control.reserves AS
 SELECT wi.id AS item_id,
    sum(ri.quantity) AS quantity_reserve
   FROM ((depir_inventory_control.requests r
     JOIN depir_inventory_control.requests_items ri ON ((ri.request_id = r.id)))
     JOIN depir_inventory_control.warehouse_items wi ON ((wi.id = ri.item_id)))
  WHERE ((r.status_id >= 3) AND (r.status_id <= 4))
  GROUP BY wi.id;


ALTER VIEW depir_inventory_control.reserves OWNER TO postgres;

--
-- Name: roles_settings; Type: TABLE; Schema: depir_inventory_control; Owner: postgres
--

CREATE TABLE depir_inventory_control.roles_settings (
    user_id integer NOT NULL,
    role text DEFAULT 'customer'::text NOT NULL
);


ALTER TABLE depir_inventory_control.roles_settings OWNER TO postgres;

--
-- Name: COLUMN roles_settings.role; Type: COMMENT; Schema: depir_inventory_control; Owner: postgres
--

COMMENT ON COLUMN depir_inventory_control.roles_settings.role IS 'роль пользователя';


--
-- Name: statuses_id_seq; Type: SEQUENCE; Schema: depir_inventory_control; Owner: postgres
--

CREATE SEQUENCE depir_inventory_control.statuses_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE depir_inventory_control.statuses_id_seq OWNER TO postgres;

--
-- Name: statuses_id_seq; Type: SEQUENCE OWNED BY; Schema: depir_inventory_control; Owner: postgres
--

ALTER SEQUENCE depir_inventory_control.statuses_id_seq OWNED BY depir_inventory_control.statuses.id;


--
-- Name: tg_chats; Type: TABLE; Schema: depir_inventory_control; Owner: postgres
--

CREATE TABLE depir_inventory_control.tg_chats (
    chat_id bigint NOT NULL,
    enabled boolean NOT NULL
);


ALTER TABLE depir_inventory_control.tg_chats OWNER TO postgres;

--
-- Name: warehouse_items_id_seq; Type: SEQUENCE; Schema: depir_inventory_control; Owner: postgres
--

CREATE SEQUENCE depir_inventory_control.warehouse_items_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE depir_inventory_control.warehouse_items_id_seq OWNER TO postgres;

--
-- Name: warehouse_items_id_seq; Type: SEQUENCE OWNED BY; Schema: depir_inventory_control; Owner: postgres
--

ALTER SEQUENCE depir_inventory_control.warehouse_items_id_seq OWNED BY depir_inventory_control.warehouse_items.id;


--
-- Name: requests id; Type: DEFAULT; Schema: depir_inventory_control; Owner: postgres
--

ALTER TABLE ONLY depir_inventory_control.requests ALTER COLUMN id SET DEFAULT nextval('depir_inventory_control.requests_id_seq'::regclass);


--
-- Name: statuses id; Type: DEFAULT; Schema: depir_inventory_control; Owner: postgres
--

ALTER TABLE ONLY depir_inventory_control.statuses ALTER COLUMN id SET DEFAULT nextval('depir_inventory_control.statuses_id_seq'::regclass);


--
-- Name: warehouse_items id; Type: DEFAULT; Schema: depir_inventory_control; Owner: postgres
--

ALTER TABLE ONLY depir_inventory_control.warehouse_items ALTER COLUMN id SET DEFAULT nextval('depir_inventory_control.warehouse_items_id_seq'::regclass);


--
-- Name: journal_warehouse journal_warehouse_pk; Type: CONSTRAINT; Schema: depir_inventory_control; Owner: postgres
--

ALTER TABLE ONLY depir_inventory_control.journal_warehouse
    ADD CONSTRAINT journal_warehouse_pk PRIMARY KEY (event_id);


--
-- Name: requests_items requests_items_pk; Type: CONSTRAINT; Schema: depir_inventory_control; Owner: postgres
--

ALTER TABLE ONLY depir_inventory_control.requests_items
    ADD CONSTRAINT requests_items_pk PRIMARY KEY (request_id, item_id);


--
-- Name: requests requests_pk; Type: CONSTRAINT; Schema: depir_inventory_control; Owner: postgres
--

ALTER TABLE ONLY depir_inventory_control.requests
    ADD CONSTRAINT requests_pk PRIMARY KEY (id);


--
-- Name: roles_settings roles_settings_pk; Type: CONSTRAINT; Schema: depir_inventory_control; Owner: postgres
--

ALTER TABLE ONLY depir_inventory_control.roles_settings
    ADD CONSTRAINT roles_settings_pk PRIMARY KEY (user_id);


--
-- Name: statuses statuses_pk; Type: CONSTRAINT; Schema: depir_inventory_control; Owner: postgres
--

ALTER TABLE ONLY depir_inventory_control.statuses
    ADD CONSTRAINT statuses_pk PRIMARY KEY (id);


--
-- Name: warehouse_items warehouse_items_pk; Type: CONSTRAINT; Schema: depir_inventory_control; Owner: postgres
--

ALTER TABLE ONLY depir_inventory_control.warehouse_items
    ADD CONSTRAINT warehouse_items_pk PRIMARY KEY (id);


--
-- Name: warehouse_items warehouse_items_un; Type: CONSTRAINT; Schema: depir_inventory_control; Owner: postgres
--

ALTER TABLE ONLY depir_inventory_control.warehouse_items
    ADD CONSTRAINT warehouse_items_un UNIQUE (label);


--
-- Name: journal_is_notified_idx; Type: INDEX; Schema: depir_inventory_control; Owner: postgres
--

CREATE INDEX journal_is_notified_idx ON depir_inventory_control.journal USING btree (is_notified);


--
-- Name: journal_request_id_idx; Type: INDEX; Schema: depir_inventory_control; Owner: postgres
--

CREATE INDEX journal_request_id_idx ON depir_inventory_control.journal USING btree (request_id);


--
-- Name: journal_status_id_idx; Type: INDEX; Schema: depir_inventory_control; Owner: postgres
--

CREATE INDEX journal_status_id_idx ON depir_inventory_control.journal USING btree (status_id);


--
-- Name: journal_warehouse_event_time_idx; Type: INDEX; Schema: depir_inventory_control; Owner: postgres
--

CREATE INDEX journal_warehouse_event_time_idx ON depir_inventory_control.journal_warehouse USING btree (event_time DESC);


--
-- Name: journal_warehouse_event_type_idx; Type: INDEX; Schema: depir_inventory_control; Owner: postgres
--

CREATE INDEX journal_warehouse_event_type_idx ON depir_inventory_control.journal_warehouse USING hash (event_type);


--
-- Name: journal_warehouse_item_id_idx; Type: INDEX; Schema: depir_inventory_control; Owner: postgres
--

CREATE INDEX journal_warehouse_item_id_idx ON depir_inventory_control.journal_warehouse USING btree (item_id);


--
-- Name: requests_created_idx; Type: INDEX; Schema: depir_inventory_control; Owner: postgres
--

CREATE INDEX requests_created_idx ON depir_inventory_control.requests USING btree (created DESC);


--
-- Name: requests_customer_id_idx; Type: INDEX; Schema: depir_inventory_control; Owner: postgres
--

CREATE INDEX requests_customer_id_idx ON depir_inventory_control.requests USING btree (customer_id);


--
-- Name: requests_executor_id_idx; Type: INDEX; Schema: depir_inventory_control; Owner: postgres
--

CREATE INDEX requests_executor_id_idx ON depir_inventory_control.requests USING btree (executor_id);


--
-- Name: requests_items_issued_idx; Type: INDEX; Schema: depir_inventory_control; Owner: postgres
--

CREATE INDEX requests_items_issued_idx ON depir_inventory_control.requests_items USING btree (issued);


--
-- Name: requests_status_id_idx; Type: INDEX; Schema: depir_inventory_control; Owner: postgres
--

CREATE INDEX requests_status_id_idx ON depir_inventory_control.requests USING btree (status_id);


--
-- Name: roles_settings_role_idx; Type: INDEX; Schema: depir_inventory_control; Owner: postgres
--

CREATE INDEX roles_settings_role_idx ON depir_inventory_control.roles_settings USING btree (role);


--
-- Name: tg_chats_chat_id_idx; Type: INDEX; Schema: depir_inventory_control; Owner: postgres
--

CREATE INDEX tg_chats_chat_id_idx ON depir_inventory_control.tg_chats USING btree (chat_id, enabled);


--
-- Name: warehouse_items_file_uuid_idx; Type: INDEX; Schema: depir_inventory_control; Owner: postgres
--

CREATE INDEX warehouse_items_file_uuid_idx ON depir_inventory_control.warehouse_items USING btree (file_uuid);


--
-- Name: requests on_issuing; Type: TRIGGER; Schema: depir_inventory_control; Owner: postgres
--

CREATE TRIGGER on_issuing AFTER UPDATE ON depir_inventory_control.requests FOR EACH ROW EXECUTE FUNCTION depir_inventory_control.trigger_issuing_request();


--
-- Name: journal journal_fk; Type: FK CONSTRAINT; Schema: depir_inventory_control; Owner: postgres
--

ALTER TABLE ONLY depir_inventory_control.journal
    ADD CONSTRAINT journal_fk FOREIGN KEY (request_id) REFERENCES depir_inventory_control.requests(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: journal journal_fk_1; Type: FK CONSTRAINT; Schema: depir_inventory_control; Owner: postgres
--

ALTER TABLE ONLY depir_inventory_control.journal
    ADD CONSTRAINT journal_fk_1 FOREIGN KEY (status_id) REFERENCES depir_inventory_control.statuses(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: journal journal_fk_2; Type: FK CONSTRAINT; Schema: depir_inventory_control; Owner: postgres
--

ALTER TABLE ONLY depir_inventory_control.journal
    ADD CONSTRAINT journal_fk_2 FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: journal_warehouse journal_warehouse_fk_wh; Type: FK CONSTRAINT; Schema: depir_inventory_control; Owner: postgres
--

ALTER TABLE ONLY depir_inventory_control.journal_warehouse
    ADD CONSTRAINT journal_warehouse_fk_wh FOREIGN KEY (item_id) REFERENCES depir_inventory_control.warehouse_items(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: requests request_customer_fk; Type: FK CONSTRAINT; Schema: depir_inventory_control; Owner: postgres
--

ALTER TABLE ONLY depir_inventory_control.requests
    ADD CONSTRAINT request_customer_fk FOREIGN KEY (customer_id) REFERENCES public.users(id) ON UPDATE CASCADE;


--
-- Name: requests requests_executor_fk; Type: FK CONSTRAINT; Schema: depir_inventory_control; Owner: postgres
--

ALTER TABLE ONLY depir_inventory_control.requests
    ADD CONSTRAINT requests_executor_fk FOREIGN KEY (executor_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: requests requests_fk; Type: FK CONSTRAINT; Schema: depir_inventory_control; Owner: postgres
--

ALTER TABLE ONLY depir_inventory_control.requests
    ADD CONSTRAINT requests_fk FOREIGN KEY (status_id) REFERENCES depir_inventory_control.statuses(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: requests_items requests_items_fk; Type: FK CONSTRAINT; Schema: depir_inventory_control; Owner: postgres
--

ALTER TABLE ONLY depir_inventory_control.requests_items
    ADD CONSTRAINT requests_items_fk FOREIGN KEY (request_id) REFERENCES depir_inventory_control.requests(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: requests_items requests_items_fk_1; Type: FK CONSTRAINT; Schema: depir_inventory_control; Owner: postgres
--

ALTER TABLE ONLY depir_inventory_control.requests_items
    ADD CONSTRAINT requests_items_fk_1 FOREIGN KEY (item_id) REFERENCES depir_inventory_control.warehouse_items(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: requests requests_status_fk; Type: FK CONSTRAINT; Schema: depir_inventory_control; Owner: postgres
--

ALTER TABLE ONLY depir_inventory_control.requests
    ADD CONSTRAINT requests_status_fk FOREIGN KEY (status_id) REFERENCES depir_inventory_control.statuses(id) ON UPDATE CASCADE;


--
-- Name: roles_settings roles_settings_fk; Type: FK CONSTRAINT; Schema: depir_inventory_control; Owner: postgres
--

ALTER TABLE ONLY depir_inventory_control.roles_settings
    ADD CONSTRAINT roles_settings_fk FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: SCHEMA depir_inventory_control; Type: ACL; Schema: -; Owner: app_depir_inventory_control
--

GRANT ALL ON SCHEMA depir_inventory_control TO dev_super_user;


--
-- Name: TABLE requests; Type: ACL; Schema: depir_inventory_control; Owner: postgres
--

GRANT ALL ON TABLE depir_inventory_control.requests TO app_depir_inventory_control;


--
-- Name: TABLE requests_items; Type: ACL; Schema: depir_inventory_control; Owner: postgres
--

GRANT ALL ON TABLE depir_inventory_control.requests_items TO app_depir_inventory_control;


--
-- Name: TABLE warehouse_items; Type: ACL; Schema: depir_inventory_control; Owner: postgres
--

GRANT ALL ON TABLE depir_inventory_control.warehouse_items TO app_depir_inventory_control;


--
-- Name: TABLE issuance_reports; Type: ACL; Schema: depir_inventory_control; Owner: postgres
--

GRANT ALL ON TABLE depir_inventory_control.issuance_reports TO group_megaplan;
GRANT ALL ON TABLE depir_inventory_control.issuance_reports TO app_depir_inventory_control;


--
-- Name: TABLE journal; Type: ACL; Schema: depir_inventory_control; Owner: postgres
--

GRANT ALL ON TABLE depir_inventory_control.journal TO app_depir_inventory_control;


--
-- Name: TABLE journal_warehouse; Type: ACL; Schema: depir_inventory_control; Owner: postgres
--

GRANT ALL ON TABLE depir_inventory_control.journal_warehouse TO group_megaplan;
GRANT ALL ON TABLE depir_inventory_control.journal_warehouse TO app_depir_inventory_control;


--
-- Name: SEQUENCE requests_id_seq; Type: ACL; Schema: depir_inventory_control; Owner: postgres
--

GRANT SELECT,USAGE ON SEQUENCE depir_inventory_control.requests_id_seq TO app_depir_inventory_control;


--
-- Name: TABLE statuses; Type: ACL; Schema: depir_inventory_control; Owner: postgres
--

GRANT ALL ON TABLE depir_inventory_control.statuses TO app_depir_inventory_control;


--
-- Name: TABLE reserves; Type: ACL; Schema: depir_inventory_control; Owner: postgres
--

GRANT ALL ON TABLE depir_inventory_control.reserves TO group_megaplan;
GRANT ALL ON TABLE depir_inventory_control.reserves TO app_depir_inventory_control;


--
-- Name: TABLE roles_settings; Type: ACL; Schema: depir_inventory_control; Owner: postgres
--

GRANT ALL ON TABLE depir_inventory_control.roles_settings TO app_depir_inventory_control;


--
-- Name: SEQUENCE statuses_id_seq; Type: ACL; Schema: depir_inventory_control; Owner: postgres
--

GRANT SELECT,USAGE ON SEQUENCE depir_inventory_control.statuses_id_seq TO app_depir_inventory_control;


--
-- Name: TABLE tg_chats; Type: ACL; Schema: depir_inventory_control; Owner: postgres
--

GRANT ALL ON TABLE depir_inventory_control.tg_chats TO app_depir_inventory_control;


--
-- Name: SEQUENCE warehouse_items_id_seq; Type: ACL; Schema: depir_inventory_control; Owner: postgres
--

GRANT SELECT,USAGE ON SEQUENCE depir_inventory_control.warehouse_items_id_seq TO app_depir_inventory_control;


--
-- PostgreSQL database dump complete
--

