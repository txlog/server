# How to Discover LDAP Filters for Your Directory

`LDAP_USER_FILTER` and `LDAP_GROUP_FILTER` must agree with the schema of your directory. The defaults (`(uid=%s)` and
`(member=%s)`) are correct for a standard OpenLDAP. They are not correct for Active Directory or for a posixGroup. This
guide shows how to find the correct values.

First, look at the table in the [LDAP configuration reference](../reference/ldap-configuration.md). It has the filters
of the most common directories. If they do not work, continue with this guide.

## Use the Script

[`scripts/ldap-discovery.sh`](../../scripts/ldap-discovery.sh) asks for your connection data, reads the directory and
shows the filters:

```bash
./scripts/ldap-discovery.sh
```

The steps that follow show how to do the same work manually.

## Prerequisites

Install the OpenLDAP client tools:

```bash
sudo dnf install openldap-clients     # Red Hat, AlmaLinux, Rocky, Fedora
sudo apt install ldap-utils           # Debian, Ubuntu
brew install openldap                 # macOS
```

Set the connection data. All the commands in this guide use these variables:

```bash
LDAPURI=ldap://ldap.example.com:389
BASE=dc=example,dc=com
BIND="-D cn=readonly,dc=example,dc=com -w password"   # or just -x for anonymous
```

Make sure that you can connect to the directory:

```bash
ldapsearch -H "$LDAPURI" $BIND -b "$BASE" -s base
```

If you get an access error, you must have a service account. See
[How to Configure LDAP Authentication](configure-ldap.md).

## Step 1: Find the Location of the Users

Show the organizational units at the top level:

```bash
ldapsearch -H "$LDAPURI" $BIND -b "$BASE" -s one dn
```

Then find real users below the base:

```bash
ldapsearch -H "$LDAPURI" $BIND -b "$BASE" "(objectClass=person)" dn | head
```

The DNs in the result show the value of `LDAP_BASE_DN`. Use the smallest subtree that contains **all** the users who
must have access. If the users are in more than one OU, use the common parent of those OUs.

## Step 2: Find the Attribute for the Sign-In

Look at the entry of one user. Find the attribute that contains the name that the user enters on the sign-in form:

```bash
ldapsearch -H "$LDAPURI" $BIND -b "$BASE" "(cn=John Doe)" \
  uid cn sAMAccountName userPrincipalName mail
```

Use that attribute in the filter:

| Attribute           | `LDAP_USER_FILTER`       |
| ------------------- | ------------------------ |
| `uid`               | `(uid=%s)`               |
| `sAMAccountName`    | `(sAMAccountName=%s)`    |
| `userPrincipalName` | `(userPrincipalName=%s)` |
| `mail`              | `(mail=%s)`              |

Test the filter. Replace `%s` with a real username:

```bash
ldapsearch -H "$LDAPURI" $BIND -b "$BASE" "(uid=john)" dn
```

- If the result has one entry, the filter is correct.
- If the result has no entry, the attribute is wrong.
- If the result has more than one entry, the attribute is not unique. Use a different attribute.

## Step 3: Find the Attribute for the Group Membership

Look at one of the groups that you will use:

```bash
ldapsearch -H "$LDAPURI" $BIND -b "cn=admins,ou=groups,$BASE" \
  objectClass member uniqueMember memberUid
```

The `objectClass` and the member attribute show the correct filter:

| objectClass          | Member attribute | `LDAP_GROUP_FILTER` | Value of `%s` |
| -------------------- | ---------------- | ------------------- | ------------- |
| `groupOfNames`       | `member`         | `(member=%s)`       | the full DN   |
| `groupOfUniqueNames` | `uniqueMember`   | `(uniqueMember=%s)` | the full DN   |
| `group` (AD)         | `member`         | `(member=%s)`       | the full DN   |
| `posixGroup`         | `memberUid`      | `(memberUid=%s)`    | only the uid  |

> [!IMPORTANT]
> A `posixGroup` records its members by uid (`john`). The other groups use a full DN
> (`uid=john,ou=users,dc=example,dc=com`). If you use the wrong filter, no user can sign in. The log then shows "not a
> member of any authorized group".

Test the filter:

```bash
# For member/uniqueMember, pass the user's full DN
ldapsearch -H "$LDAPURI" $BIND -b "cn=admins,ou=groups,$BASE" \
  "(member=uid=john,ou=users,$BASE)" dn

# For memberUid, pass the bare uid
ldapsearch -H "$LDAPURI" $BIND -b "cn=admins,ou=groups,$BASE" \
  "(memberUid=john)" dn
```

If the result has one entry, the user is in the group and the filter is correct.

## Step 4: Write the Configuration

```bash
LDAP_BASE_DN=ou=users,dc=example,dc=com
LDAP_USER_FILTER=(uid=%s)
LDAP_ADMIN_GROUP=cn=admins,ou=groups,dc=example,dc=com
LDAP_VIEWER_GROUP=cn=viewers,ou=groups,dc=example,dc=com
LDAP_GROUP_FILTER=(member=%s)
```

Restart the server and sign in. If the sign-in fails, set `LOG_LEVEL=DEBUG` and try again. The log then shows the full
user filter. Use that filter with `ldapsearch` and compare the results.
