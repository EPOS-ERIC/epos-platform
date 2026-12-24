FROM python:3.14-alpine

WORKDIR /eval
RUN pip install --no-cache-dir jsonpatch==1.33 jsonpointer==3.0.0
COPY eval.py cases.json ./

ENTRYPOINT ["python", "-u", "eval.py"]
