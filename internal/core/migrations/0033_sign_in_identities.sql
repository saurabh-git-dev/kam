-- description: The identities of every sign-in kind are named for sign-in, not OpenID Connect
-- migrate: up
ALTER TABLE oidc_identities RENAME TO sign_in_identities;
ALTER TABLE sign_in_identities RENAME CONSTRAINT oidc_identities_pkey TO sign_in_identities_pkey;
ALTER TABLE sign_in_identities RENAME CONSTRAINT oidc_identities_issuer_person_id_key TO sign_in_identities_issuer_person_id_key;
ALTER TABLE sign_in_identities RENAME CONSTRAINT oidc_identities_person_id_fkey TO sign_in_identities_person_id_fkey;
-- migrate: down
ALTER TABLE sign_in_identities RENAME CONSTRAINT sign_in_identities_person_id_fkey TO oidc_identities_person_id_fkey;
ALTER TABLE sign_in_identities RENAME CONSTRAINT sign_in_identities_issuer_person_id_key TO oidc_identities_issuer_person_id_key;
ALTER TABLE sign_in_identities RENAME CONSTRAINT sign_in_identities_pkey TO oidc_identities_pkey;
ALTER TABLE sign_in_identities RENAME TO oidc_identities;
