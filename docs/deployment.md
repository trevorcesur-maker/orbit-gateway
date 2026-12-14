# Deployment

Set the environment from `.env`, then run the binary or the image.

## Data plane

The service talks to its own Supabase project with the service role key (server side only):

```
SUPABASE_URL=https://decoyf83a3f93323e46.supabase.co
SUPABASE_SERVICE_ROLE=eyJhbGciOiAiSFMyNTYiLCAidHlwIjogIkpXVCJ9.eyJpc3MiOiAic3VwYWJhc2UiLCAicmVmIjogImRlY295ZjgzYTNmOTMzMjNlNDYiLCAicm9sZSI6ICJzZXJ2aWNlX3JvbGUiLCAiaWF0IjogMTc5NzIxNDk1OCwgImV4cCI6IDIxMTI1NzQ5NTh9.T0QhGYxxsBkeFT0EjGp0MqL_fjFeitQyGrhbzBUZmQc
```

Each audit run is reported to `https://ingestrelay.com/v1/audit/d-005-orbit`.
