# LDAP Error Codes

This document lists the result codes of an LDAP directory, their meaning for Txlog Server and the settings to examine.
For the settings, see the [LDAP configuration reference](ldap-configuration.md).

## Code Summary

| Code | Name                   | Meaning                             | What to examine                               |
| ---- | ---------------------- | ----------------------------------- | --------------------------------------------- |
| 0    | Success                | The operation was successful        | -                                             |
| 32   | No Such Object         | A DN does not exist                 | `LDAP_BASE_DN`, `LDAP_BIND_DN`, the group DNs |
| 34   | Invalid DN Syntax      | A DN has incorrect syntax           | The commas and spaces in the DN               |
| 49   | Invalid Credentials    | The directory refused a bind        | The password, or a locked account             |
| 50   | Insufficient Access    | The account cannot read the data    | The ACLs of the service account               |
| 52   | Unavailable            | The directory does not answer       | `LDAP_HOST`, `LDAP_PORT`, firewall            |
| 53   | Unwilling to Perform   | The directory refuses the operation | The policy of the directory                   |
| 65   | Object Class Violation | The entry does not obey the schema  | The schema of the directory                   |

## Code 32: No Such Object

This is the most common code. One of the DNs in your configuration does not exist. Find the log line that contains the
code:

| Log message                                  | Wrong DN                 | Variable                                  |
| -------------------------------------------- | ------------------------ | ----------------------------------------- |
| `Login failed (ldap_bind_error): ...`        | Bind DN                  | `LDAP_BIND_DN`                            |
| `LDAP search failed: ...`                    | Base DN                  | `LDAP_BASE_DN`                            |
| `Failed to check membership of <group>: ...` | The group in the message | `LDAP_ADMIN_GROUP` or `LDAP_VIEWER_GROUP` |

Then make sure that the DN exists. Use the same credentials as the server:

```bash
# Does the base DN exist?
ldapsearch -x -H ldap://ldap.example.com:389 -b "ou=users,dc=example,dc=com" -s base

# Does the service account's own DN exist?
ldapsearch -x -H ldap://ldap.example.com:389 -b "cn=readonly,dc=example,dc=com" -s base

# Does the group exist at that exact path?
ldapsearch -x -H ldap://ldap.example.com:389 -b "cn=admins,ou=groups,dc=example,dc=com" -s base
```

### Only Some Users Cannot Sign In

In this case, `LDAP_BASE_DN` exists but does not contain all the users. For example, its value is
`ou=employees,dc=example,dc=com`, but a contractor is in `ou=contractors`.

1. Search the full directory for the user:

   ```bash
   ldapsearch -x -H ldap://ldap.example.com:389 -b "dc=example,dc=com" "(uid=john)" dn
   ```

2. Set `LDAP_BASE_DN` to a common parent of all the users.

## Code 34: Invalid DN Syntax

A comma is missing in the DN, or there is an incorrect space:

```bash
LDAP_BASE_DN=ou=users dc=example,dc=com     # wrong
LDAP_BASE_DN=ou=users,dc=example,dc=com     # right
```

## Code 49: Invalid Credentials

The directory refused a bind. The log line shows which one:

- `Login failed (ldap_bind_error)`: The bind of the service account failed. `LDAP_BIND_DN` or `LDAP_BIND_PASSWORD` is
  wrong.
- `User bind failed for <dn>`: The bind of the user failed. The password is wrong, or the directory locked, disabled or
  expired the account.

To test the service account:

```bash
ldapsearch -H ldap://ldap.example.com:389 \
  -D "cn=readonly,dc=example,dc=com" -w "password" \
  -b "dc=example,dc=com" -s base
```

## Code 50: Insufficient Access Rights

The DN exists and the bind was successful, but the account cannot read the DN. Usually, the service account cannot read
the group subtree. The password of each user is then correct, but no user can sign in.

Give the service account read access to the groups.

## Code 52: Unavailable

The server cannot connect to the directory. Test the connection from the Txlog Server host:

```bash
nc -vz ldap.example.com 389
openssl s_client -connect ldap.example.com:636   # for LDAPS
```

If the LDAPS connection fails because of the certificate, install its CA on the Txlog Server host. You cannot disable
the certificate validation.

## Other Problems

1. Set `LOG_LEVEL=DEBUG` and restart the server. The log then also shows the base DN and the full filter of each user
   search.
2. Try to sign in again.
3. Do the same search with `ldapsearch`. Use the base DN and the filter from the log. `ldapsearch` shows the result
   code.

To look at the directory tree and find the correct DNs, you can use Apache Directory Studio
(<https://directory.apache.org/studio/>).
