# How to Configure LDAP Authentication

Connect Txlog Server to an LDAP directory, such as Active Directory, OpenLDAP or FreeIPA. Then users can sign in with
their directory credentials.

## Prerequisites

- The Txlog Server host can connect to the directory.
- You know the base DN of the user entries.
- You know the DN of one or more groups whose members must have access.
- If your directory refuses anonymous searches, you have a service account (bind DN and password). Step 1 shows if this
  is necessary.

## Step 1: Find Out if You Must Have a Service Account

Do an anonymous search for a real user:

```bash
ldapsearch -x -H ldap://ldap.example.com:389 \
  -b "ou=users,dc=example,dc=com" "(uid=youruser)"
```

- If the command shows the entry, a service account is not necessary.
- If the command shows an access error, you must have a service account. This is usual with Active Directory.

## Step 2: Set the Connection Variables

Set these variables in your `.env` file:

```bash
LDAP_HOST=ldap.example.com
LDAP_PORT=389            # 636 for LDAPS
LDAP_USE_TLS=false       # true for LDAPS
```

> [!IMPORTANT]
> With `LDAP_USE_TLS=true`, the server always examines the certificate of the directory. You cannot disable this,
> because the connection carries the password of the user. If your directory uses a private CA, install that CA on the
> Txlog Server host.

If step 1 showed that you must have a service account, add it:

```bash
LDAP_BIND_DN=cn=readonly,dc=example,dc=com
LDAP_BIND_PASSWORD=secret
```

Give this account only read access to the user and group subtrees.

## Step 3: Set the Search and Group Variables

```bash
# Where user entries live
LDAP_BASE_DN=ou=users,dc=example,dc=com

# How to find a user from the name typed on the login form
LDAP_USER_FILTER=(uid=%s)              # (sAMAccountName=%s) for Active Directory

# Who gets in, and as what. At least one of the two is required.
LDAP_ADMIN_GROUP=cn=txlog-admins,ou=groups,dc=example,dc=com
LDAP_VIEWER_GROUP=cn=txlog-viewers,ou=groups,dc=example,dc=com

# How membership is recorded in those groups
LDAP_GROUP_FILTER=(member=%s)          # (memberUid=%s) for posixGroup
```

A user who is in neither group cannot sign in, even with the correct password.

If you do not know the filters of your directory:

- See the table in the [LDAP configuration reference](../reference/ldap-configuration.md).
- Or follow the guide [Discover LDAP Filters](discover-ldap-filters.md).

## Step 4: Restart and Test

1. Restart the server.
2. Sign in at `/login` as a user of the admin group. Make sure that the user can open the admin panel.
3. Sign in as a user of the viewer group. Make sure that the user cannot open the admin panel.

## Troubleshooting

For each failed sign-in, the server log has a line `Login failed (<code>): <reason>`. To also see the base DN and the
full filter, set `LOG_LEVEL=DEBUG`.

- **`user not found`**: `LDAP_BASE_DN` does not contain the user, or `LDAP_USER_FILTER` has the wrong attribute. Do the
  search of step 1 again, with the filter that you configured.
- **`ldap_bind_error`**: `LDAP_BIND_DN` or `LDAP_BIND_PASSWORD` is wrong.
- **`not a member of any authorized group`**: The password is correct, but the server did not find the user in a group.
  The DN of the group is wrong, or `LDAP_GROUP_FILTER` does not agree with the group. A `posixGroup` uses `memberUid`
  with the uid. Other groups use a full DN.
- **`ldap_connection_error`**: Examine `LDAP_HOST`, `LDAP_PORT` and the firewall. Also make sure that the server trusts
  the certificate.

For LDAP result codes, such as 32, 49 and 50, see [LDAP Error Codes](../reference/ldap-error-codes.md).
