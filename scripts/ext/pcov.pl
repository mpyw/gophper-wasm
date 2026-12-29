# pcov replaces the VM's loop, at the cost of its speed and of pcntl_fork().
# Elsewhere, installing it says that this is wanted. Here it is always built
# in, so it waits for pcov.enabled=1.
s/"pcov\.enabled", "1"/"pcov.enabled", "0"/;
