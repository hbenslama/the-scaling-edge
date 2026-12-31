# Part IX. Security by Design

[All solutions](README.md) · [Lire en français](../corriges/09-partie-ix.md)

## P081 · Zero Trust

### Question 1

**Problem.** Why is a VPN, even protected by MFA, not enough to achieve zero trust?

**Short answer.** The VPN gives access to the whole network once connected; zero trust checks every request, every resource, every time.

**Explanation.** Example: an agent's workstation, connected to the VPN, is infected. From it, the attacker sees every machine on the network and tries each one. With an enforcement point in front of each service, they only have the agent's rights, from a device deemed healthy, with a second factor for sensitive actions, and every refusal is logged.

### Question 2

**Problem.** Why does the PEP distinguish 401 and 403 responses, and why does it not return the reason for refusal?

**Short answer.** 401: no valid identity; 403: known identity but forbidden action. Giving the reason helps an attacker refine.

**Explanation.** 401 tells the application "log the person in again"; 403 tells it that logging in again will not help. Mixing them up creates login loops. The precise reason ("support role missing") goes into the audit log, with a correlation ID that the user can give to support: they are helped, the attacker learns nothing.

### Exercise

**Problem.** Add to `Decide` a risk level supplied by the identity provider, refuse refunds above the low level, and write the matching test.

**Short answer.** Read the risk level in the token; refuse the refund above the low level; test with two tokens, low risk accepted, medium refused.

**Explanation.** DecideWithRisk applies after the rules and can only refuse: a low risk never replaces the role, the managed device or multi-factor. A missing or unknown level is refused for refunds. Reading an order stays possible at medium risk. In your code, add the field to the signed Claims, never to a header the client can write.

**Tested code:** [`p081-zero-confiance/solution_test.go`](../en/p081-zero-confiance/solution_test.go)


## P082 · Federated Identity

### Question 1

**Problem.** Why does PKCE protect even a mobile app that cannot keep any secret?

**Short answer.** An intercepted authorization code is useless without the verifier, kept by the application that started the request.

**Explanation.** How an attack unfolds: a malicious app on the phone registers for the same return address and receives the code. To exchange it, it needs the verifier, a random value created for this login and kept in the real app's memory. The server has only seen its hash, from which the original cannot be recovered.

### Question 2

**Problem.** An agent leaves Scena at 5 p.m. How long do they keep access to the API, and how do you reduce it?

**Short answer.** Until their access token expires. Reduce it: short tokens, revoking the refresh token on departure, a deprovisioning event.

**Explanation.** With one-hour tokens, the agent keeps access until 6 pm; with ten minutes, until 5:10 pm. For sensitive actions, do not wait: query the identity provider at each refund. Also check the access outside this circuit: personal API keys, database sessions, shared accounts. Those are the ones people forget.

### Exercise

**Problem.** Add the check of a role claim for the back office.

**Short answer.** Read the roles claim of the validated token and deny back-office access without the required role.

**Explanation.** RequireRole calls Verify first: reading the roles of an unverified token would mean taking the attacker's word for it. The test tries an empty list, a null value and a string instead of a list: all are refused. Answer 401 if the token is bad, 403 if the role is missing. The claim's name varies by provider (roles, groups): put it in the configuration.

**Tested code:** [`p082-identite-federee/solution_test.go`](../en/p082-identite-federee/solution_test.go)


## P083 · Gatekeeper

### Exercise

**Problem.** Validate the body with a JSON schema.

**Short answer.** Validate the body against the JSON schema before passing it on; reject any unknown field.

**Explanation.** Validate refuses an unknown field, a wrong type, an out-of-range value and two documents stuck together. The "price" field in the test is the classic attack: hoping the service will accept it. The code uses a Go struct to stay dependency-free; with JSON Schema, the equivalent line is additionalProperties: false. The body that was read is put back for the service.

**Tested code:** [`p083-gardien/solution_test.go`](../en/p083-gardien/solution_test.go)


## P084 · Defense in Depth

### Exercise

**Problem.** Add a detection barrier that alerts.

**Short answer.** A barrier that logs and alerts instead of blocking, for example an account that downloads a hundred prescriptions in a minute.

**Explanation.** Watch observes what the barriers let through: each single-row read is allowed, but 150 in 30 seconds do not look like an agent. It alerts once, when crossing the threshold, and blocks nothing: a genuine peak of activity must not stop support. Set the threshold from a month of history, and write down what the person receiving the alert does.

**Tested code:** [`p084-defense-profondeur/solution_test.go`](../en/p084-defense-profondeur/solution_test.go)


## P085 · Least Privilege

### Exercise

**Problem.** Write the minimal policy for the Tickets service.

**Short answer.** Read and write on the tickets table and the ticket PDF objects, nothing else, with a condition on the environment tag.

**Explanation.** On AWS: dynamodb:GetItem, PutItem and UpdateItem on the tickets table; s3:GetObject and PutObject on tickets/*. No DeleteItem, no Scan, no ListBucket: the service does not need them, and they are the actions of a mass theft. Start from zero, run the tests, add what is refused. After a month, check the rights never used.


## P086 · Secrets Management and Rotation

### Exercise

**Problem.** Rotate the database password with no outage.

**Short answer.** Create a second user, deploy its password, switch over, then rotate the old one: there is always a valid password in service.

**Explanation.** With PostgreSQL: app_a and app_b, members of the same role that holds the rights. 1. Change the password of app_b, inactive. 2. Store it in the vault. 3. Instances open their new connections with app_b. 4. Wait until no app_a connection remains (pg_stat_activity). 5. Next time, swap. Set a maximum lifetime for connections, otherwise step 4 never ends.


## P087 · Encryption in Transit and at Rest

### Exercise

**Problem.** Add an encryption context tied to the order.

**Short answer.** Pass the order identifier as the encryption context: decrypting requires the same context, and each use is logged with it.

**Explanation.** The context is authenticated but not encrypted: AES-GCM takes it as additional data. The test copies order 81's ticket onto order 82: decryption fails, although the key is right. Without a context, someone able to write to the database could swap two tickets unseen. Put nothing secret in it: it appears in clear in the KMS logs.

**Tested code:** [`p087-chiffrement/solution_test.go`](../en/p087-chiffrement/solution_test.go)


## P088 · Mutual TLS Between Services

### Exercise

**Problem.** Write the Istio policy for refunds.

**Short answer.** An AuthorizationPolicy that allows only the Order service’s identity to call the refunds service, on POST /refunds.

**Explanation.** The rule fits in a few lines: selector on app: refunds; action: ALLOW; from.source.principals: cluster.local/ns/orders/sa/orders; to.operation: methods POST, paths /refunds. As soon as an ALLOW rule exists for a service, everything else is refused. Set PeerAuthentication to STRICT first, otherwise the caller's identity is not proven. Test from another service: the answer must be 403.


## P089 · Web Application Firewall and DDoS Protection

### Exercise

**Problem.** Limit per account rather than per IP.

**Short answer.** Replace the IP key with the authenticated account’s identifier, and keep a broad IP limit for unauthenticated requests.

**Explanation.** The test shows the two mistakes avoided: a bot on a hundred addresses only gets its 5 requests, and a hundred employees behind their company's address all go through. For anonymous visitors, the address remains the only marker, with a wide limit. The login page needs a third rule: limit failures per targeted account, since the attacker is not authenticated yet.

**Tested code:** [`p089-waf-ddos/solution_test.go`](../en/p089-waf-ddos/solution_test.go)


## P090 · Immutable Audit Log

### Exercise

**Problem.** Detect the deletion of the last entry.

**Short answer.** Regularly publish the hash of the latest entry to separate storage; on verification, the published hash must appear in the chain.

**Explanation.** Anchor keeps two things: the length and the head's hash. Cutting the end leaves a valid chain: Verify sees nothing, Matches sees that entries are missing. Filling the gap with a new entry fails too, because the hash at that position has changed. Publish the anchor every minute to an account where the log's administrator has no rights: that is the maximum time an erasure can stay unseen.

**Tested code:** [`p090-journal-audit/solution_test.go`](../en/p090-journal-audit/solution_test.go)


## Summary of part IX

### Question 1

**Problem.** Rank the five weaknesses by severity, and propose for each the pattern that addresses it.

**Short answer.** Key in the repository, shared IAM role, password sign-in, prescriptions without access control, short logs in the same account. Patterns: P086, P085, P082, P048, P090.

**Explanation.** Justification of the order: the key in the repository can be exploited right now, by anyone who has read the code, so change it today, even before cleaning the history. The shared role comes next, because it multiplies the effect of any other flaw. Prescriptions are health data: uncontrolled access to them also involves a duty to notify, to be checked with a lawyer.

### Question 2

**Problem.** A doctor’s session is stolen. Describe what the attacker can do before, then after your changes.

**Short answer.** Before: the whole back office, every prescription. After: only what the session sees, until expiry, with phishing-resistant MFA and an alert.

**Explanation.** Add a timeline. Before: the attacker downloads every prescription in one night, and the logs are erased after a few days. After: the session is worth ten minutes, the unknown device is refused, a hundred records opened in a minute trigger an alert (P084), and you know exactly which ones were seen. Knowing what to tell patients is a result in its own right.

### Question 3

**Problem.** How do you change the video key without cutting off consultations in progress?

**Short answer.** Secrets vault, two valid keys during the transition, new sessions on the new key, the old one retired when consultations end.

**Explanation.** First check that the provider accepts two keys at once. Order: create the new key, store it in the vault, let the services reread it, see in the metrics that no new session uses the old one, wait for the length of the longest consultation, then delete it. If the key has already leaked, shorten the wait and tell the doctors.

### Question 4

**Problem.** Which actions must appear in the audit log, and how long should they be kept?

**Short answer.** Sign-ins, record access, prescription creation and downloads, permission changes. Retention as regulations require, in a separate account.

**Explanation.** For each line: who, what, on which record, when, from which device, and the result, refusals included. Never write the medical content: the log would become a second health database to protect. Also log reads of the log itself. The exact duration depends on the country and on your status: ask a lawyer and write the answer in an ADR.

### Project

**Problem.** Draw the path of a prescription, from its creation to its download, with each check.

**Short answer.** Creation by the authenticated doctor, signature, encrypted storage, a short signed link for the patient, a log entry at each step.

**Explanation.** For each step, write the control and its failure. Creation: doctor role and patient in their care, otherwise 403. Signature: key in the KMS. Storage: encrypted with the prescription number as context (P087). Link: ten minutes, a single file (P048), sent after the patient authenticates and never in the email itself. Download: one audit line. Then try to open another patient's prescription.
