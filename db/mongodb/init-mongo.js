db = db.getSiblingDB('notes');

db.createUser({
    user: "mongo_user",
    pwd: "mongo_user_pwd",
    roles: [
        {
            role: "readWrite",
            db: "notes"
        }
    ]
});