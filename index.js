const STRIP_COMMENTS = /((\/\/.*$)|(\/\*[\s\S]*?\*\/))/mg;
const ARGUMENT_NAMES = /([^\s,]+)/g;


/**
 * Shuffles array in place.
 * @param {Array} a items An array containing the items.
 */
function shuffle(a) {
    var j, x, i;
    for (i = a.length - 1; i > 0; i--) {
        j = Math.floor(Math.random() * (i + 1));
        x = a[i];
        a[i] = a[j];
        a[j] = x;
    }
    return a;
}

/**
 * Find all occurences of a string(find) in an other string(source)
 * Returns an array with all indexes found
 * @param {String} source source string
 * @param {String} find string to find
 */
function indexes(source, find) {
    var result = [];
    for (i = 0; i < source.length; ++i) {
        // If you want to search case insensitive use 
        // if (source.substring(i, i + find.length).toLowerCase() == find) {
        if (source.substring(i, i + find.length) == find) {
            result.push(i);
        }
    }
    return result;
}

/**
 * Modify router to automatically create all get methods
 * @param {router} router express router
 * @param {service} service service
 */
function automaticControllerBuiler(router, service) {
    function getParamNames(func) {
        return new Promise(async (resolve, reject) => {
            try {
                var fnStr = func.toString().replace(STRIP_COMMENTS, '');
                var result = fnStr.slice(fnStr.indexOf('(') + 1, fnStr.indexOf(')')).match(ARGUMENT_NAMES);
                if (result === null)
                    result = [];
                resolve(result);
            } catch (error) {
                reject(error);
            }
        });

    }

    let methods = Object.getOwnPropertyNames(service).filter(function (p) {
        return typeof service[p] === 'function';
    });

    methods.forEach(async method => {
        let args = await getParamNames(service[method]);

        let argsStr = "";

        args.forEach(arg => {
            argsStr = argsStr + '/:' + arg;
        })

        router.get('/' + method + argsStr, async (req, res) => {
            try {
                console.time(method + 'Timer');
                let params = [];

                args.forEach(arg => {
                    params.push(req.params[arg]);
                });

                res.send(await service[method].apply(method, params));

                console.timeEnd(method + 'Timer');
            } catch (error) {
                console.log(error);
                res.send('error');
                console.timeEnd(method + 'Timer');
            }
        });
    });
}


let Utils = {
    shuffle: shuffle,

    indexes: indexes,

    automaticControllerBuiler: automaticControllerBuiler
}

module.exports = Utils;