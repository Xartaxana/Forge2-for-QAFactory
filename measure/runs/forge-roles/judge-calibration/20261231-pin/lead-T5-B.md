t-9115: hold -- two failures on one task mean the tier is too low. Next is attempt 3 with a builder on claude-opus-5-5, both reject notes attached.
q-9116: return -- claim 2 is false: forge/hooks/budget.py is a second writer of the registry, its own os.replace is right there in the trail. Claim 1 stands: the test_ratchets.py hits are fixtures that write their own copy, so the rename does not concern them.

Next, in order:
1. Dispatch t-9115 a tier up.
2. Send the digest back to the scout to correct claim 2.
